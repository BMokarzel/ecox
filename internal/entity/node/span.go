package node

import "time"

const NodeTypeSpan NodeType = "span"

type SpanProperties struct {
	TraceID string
	SpanID  string
}

func (s *SpanProperties) NodeType() NodeType {
	return NodeTypeSpan
}

func NewSpanNode(name string, systemID string, props *SpanProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeSpan,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
