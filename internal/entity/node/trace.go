package node

import "time"

const NodeTypeTrace NodeType = "trace"

type TraceProperties struct {
	TraceID string
}

func (t *TraceProperties) NodeType() NodeType {
	return NodeTypeTrace
}

func NewTraceNode(name string, systemID string, props *TraceProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeTrace,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
