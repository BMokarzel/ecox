package otlp

import (
	"encoding/hex"
	"encoding/json"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"

	"github.com/google/uuid"
)

// NodeUpsert holds everything needed to MERGE a node into Neo4j.
type NodeUpsert struct {
	ID         string
	Name       string
	NodeType   string
	SystemID   string
	PropsJSON  string
	InsertedAt time.Time
}

// EdgeUpsert holds the endpoints and type of a relationship to MERGE.
type EdgeUpsert struct {
	FromID   string
	ToID     string
	EdgeType string // CONTAINS | CALLS | EXPOSES
}

// GraphBatch is the full set of upserts produced from one OTLP export request.
type GraphBatch struct {
	Nodes []NodeUpsert
	Edges []EdgeUpsert
}

// Transform converts OTLP ResourceSpans into a GraphBatch ready for Neo4j ingestion.
//
// Graph model:
//
//	ResourceSpan.resource["service.name"] → Node{type:"service"}   (merged by name)
//	Span (any kind)                        → Node{type:"span"}      (merged by spanId)
//	Span group (traceId)                   → Node{type:"trace"}     (merged by traceId)
//
// Edges:
//
//	trace    -[:CONTAINS]→ span
//	service  -[:EXPOSES]→  span   (SERVER spans only)
//	service  -[:CALLS]→    peer   (CLIENT spans, when peer.service is known)
//	span     -[:CALLS]→    span   (parent → child)
func Transform(resourceSpans []*tracepb.ResourceSpans, systemID string) *GraphBatch {
	batch := &GraphBatch{}
	now := time.Now()

	for _, rs := range resourceSpans {
		serviceName := attr(rs.GetResource().GetAttributes(), "service.name")
		if serviceName == "" {
			serviceName = "unknown"
		}

		serviceID := deterministicID("service", serviceName)
		batch.Nodes = append(batch.Nodes, serviceNode(serviceID, serviceName, systemID, now))

		for _, ss := range rs.ScopeSpans {
			for _, span := range ss.Spans {
				traceHex := hex.EncodeToString(span.TraceId)
				spanHex := hex.EncodeToString(span.SpanId)

				traceNodeID := deterministicID("trace", traceHex)
				spanNodeID := deterministicID("span", spanHex)

				// Trace node — one per unique traceId
				batch.Nodes = append(batch.Nodes, traceNode(traceNodeID, traceHex, systemID, now))

				// Span node
				batch.Nodes = append(batch.Nodes, spanNode(spanNodeID, span, systemID, now))

				// trace -[:CONTAINS]→ span
				batch.Edges = append(batch.Edges, EdgeUpsert{traceNodeID, spanNodeID, "CONTAINS"})

				// service -[:EXPOSES]→ span (SERVER kind)
				if span.Kind == tracepb.Span_SPAN_KIND_SERVER {
					batch.Edges = append(batch.Edges, EdgeUpsert{serviceID, spanNodeID, "EXPOSES"})
				}

				// service -[:CALLS]→ peer (CLIENT kind)
				if span.Kind == tracepb.Span_SPAN_KIND_CLIENT {
					peer := attr(span.Attributes, "peer.service")
					if peer == "" {
						peer = attr(span.Attributes, "server.address")
					}
					if peer != "" && peer != serviceName {
						peerID := deterministicID("service", peer)
						batch.Nodes = append(batch.Nodes, serviceNode(peerID, peer, systemID, now))
						batch.Edges = append(batch.Edges, EdgeUpsert{serviceID, peerID, "CALLS"})
					}
				}

				// parentSpan -[:CALLS]→ span
				if len(span.ParentSpanId) > 0 && !allZero(span.ParentSpanId) {
					parentHex := hex.EncodeToString(span.ParentSpanId)
					parentNodeID := deterministicID("span", parentHex)
					batch.Edges = append(batch.Edges, EdgeUpsert{parentNodeID, spanNodeID, "CALLS"})
				}
			}
		}
	}

	return batch
}

// deterministicID produces a stable UUID for any (kind, key) pair, so that
// the same service/trace/span always gets the same graph node.
func deterministicID(kind, key string) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(kind+":"+key)).String()
}

func serviceNode(id, name, systemID string, now time.Time) NodeUpsert {
	props, _ := json.Marshal(map[string]any{"serviceName": name})
	return NodeUpsert{
		ID:         id,
		Name:       name,
		NodeType:   "service",
		SystemID:   systemID,
		PropsJSON:  string(props),
		InsertedAt: now,
	}
}

func traceNode(id, traceHex, systemID string, now time.Time) NodeUpsert {
	props, _ := json.Marshal(map[string]any{"TraceID": traceHex})
	return NodeUpsert{
		ID:         id,
		Name:       "trace:" + traceHex[:8],
		NodeType:   "trace",
		SystemID:   systemID,
		PropsJSON:  string(props),
		InsertedAt: now,
	}
}

func spanNode(id string, span *tracepb.Span, systemID string, now time.Time) NodeUpsert {
	traceHex := hex.EncodeToString(span.TraceId)
	spanHex := hex.EncodeToString(span.SpanId)

	props, _ := json.Marshal(map[string]any{
		"TraceID":           traceHex,
		"SpanID":            spanHex,
		"Kind":              span.Kind.String(),
		"StartTimeUnixNano": span.StartTimeUnixNano,
		"EndTimeUnixNano":   span.EndTimeUnixNano,
		"StatusCode":        span.GetStatus().GetCode().String(),
		"StatusMessage":     span.GetStatus().GetMessage(),
		"Attributes":        attrsToMap(span.Attributes),
	})

	return NodeUpsert{
		ID:         id,
		Name:       span.Name,
		NodeType:   "span",
		SystemID:   systemID,
		PropsJSON:  string(props),
		InsertedAt: now,
	}
}

// attr looks up a string attribute by key, returning "" if absent.
func attr(attrs []*commonpb.KeyValue, key string) string {
	for _, kv := range attrs {
		if kv.Key == key {
			if sv, ok := kv.Value.Value.(*commonpb.AnyValue_StringValue); ok {
				return sv.StringValue
			}
		}
	}
	return ""
}

func attrsToMap(attrs []*commonpb.KeyValue) map[string]any {
	m := make(map[string]any, len(attrs))
	for _, kv := range attrs {
		m[kv.Key] = anyVal(kv.Value)
	}
	return m
}

func anyVal(v *commonpb.AnyValue) any {
	if v == nil {
		return nil
	}
	switch val := v.Value.(type) {
	case *commonpb.AnyValue_StringValue:
		return val.StringValue
	case *commonpb.AnyValue_BoolValue:
		return val.BoolValue
	case *commonpb.AnyValue_IntValue:
		return val.IntValue
	case *commonpb.AnyValue_DoubleValue:
		return val.DoubleValue
	default:
		return v.String()
	}
}

func allZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}
