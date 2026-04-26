package otlp

import (
	"context"
	"net"

	"ecox/pkg/logger"

	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// SpanHandler is called with each incoming batch of ResourceSpans.
// Implementations are responsible for asynchronous dispatch if needed.
type SpanHandler func(spans []*tracepb.ResourceSpans)

// GRPCServer implements the OTLP TraceService gRPC endpoint (standard port 4317).
type GRPCServer struct {
	coltracepb.UnimplementedTraceServiceServer
	handler SpanHandler
	log     logger.Logger
}

func NewGRPCServer(handler SpanHandler, log logger.Logger) *GRPCServer {
	return &GRPCServer{handler: handler, log: log}
}

// Export receives a batch of traces from any OTLP-compatible SDK or Collector
// and forwards them to the SpanHandler.
func (s *GRPCServer) Export(
	_ context.Context,
	req *coltracepb.ExportTraceServiceRequest,
) (*coltracepb.ExportTraceServiceResponse, error) {
	s.log.Debug("otlp grpc export received", "resourceSpans", len(req.ResourceSpans))
	s.handler(req.ResourceSpans)
	return &coltracepb.ExportTraceServiceResponse{}, nil
}

// ListenAndServe starts the gRPC server on addr (e.g. ":4317") and blocks.
func (s *GRPCServer) ListenAndServe(addr string) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := grpc.NewServer()
	coltracepb.RegisterTraceServiceServer(srv, s)
	reflection.Register(srv) // enables grpcurl introspection
	s.log.Info("otlp grpc server listening", "addr", addr)
	return srv.Serve(lis)
}
