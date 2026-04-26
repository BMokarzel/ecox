package node

import "time"

const NodeTypeFlowControl NodeType = "flow_control"

type FlowControlProperties struct {
	Location NodeLocation
}

func (f *FlowControlProperties) NodeType() NodeType {
	return NodeTypeFlowControl
}

func NewFlowControlNode(name string, systemID string, props *FlowControlProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeFlowControl,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
