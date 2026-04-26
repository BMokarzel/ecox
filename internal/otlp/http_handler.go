package otlp

import (
	"io"
	"net/http"
	"strings"

	"ecox/pkg/logger"

	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// HTTPHandler handles OTLP/HTTP trace exports (standard port 4318).
// It supports both binary protobuf (application/x-protobuf) and JSON
// (application/json) content types per the OTLP/HTTP specification.
type HTTPHandler struct {
	handler SpanHandler
	log     logger.Logger
}

func NewHTTPHandler(handler SpanHandler, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{handler: handler, log: log}
}

// ServeHTTP handles POST /v1/traces.
func (h *HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 32<<20)) // 32 MB max
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	req := &coltracepb.ExportTraceServiceRequest{}
	ct := r.Header.Get("Content-Type")

	if strings.Contains(ct, "application/json") {
		if err := protojson.Unmarshal(body, req); err != nil {
			h.log.Warn("otlp http: json unmarshal failed", "err", err)
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
	} else {
		if err := proto.Unmarshal(body, req); err != nil {
			h.log.Warn("otlp http: protobuf unmarshal failed", "err", err)
			http.Error(w, "invalid protobuf body", http.StatusBadRequest)
			return
		}
	}

	h.log.Debug("otlp http export received", "resourceSpans", len(req.ResourceSpans))
	h.handler(req.ResourceSpans)

	// Respond with an empty ExportTraceServiceResponse per OTLP spec
	resp := &coltracepb.ExportTraceServiceResponse{}
	if strings.Contains(ct, "application/json") {
		respBody, _ := protojson.Marshal(resp)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(respBody)
	} else {
		respBody, _ := proto.Marshal(resp)
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
		w.Write(respBody)
	}
}
