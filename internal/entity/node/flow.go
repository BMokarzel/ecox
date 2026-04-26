package node

import "time"

const NodeTypeFlow NodeType = "flow"

type FlowProperties struct {
	Location  NodeLocation
	Condition string
	Branches  []string
}

func (f *FlowProperties) NodeType() NodeType {
	return NodeTypeFlow
}

func NewFlowNode(name string, systemID string, props *FlowProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeFlow,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
