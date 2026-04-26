package node

import "time"

const NodeTypeCapability NodeType = "capability"

type CapabilityProperties struct{}

func (c *CapabilityProperties) NodeType() NodeType {
	return NodeTypeCapability
}

func NewCapabilityNode(name string, systemID string, props *CapabilityProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCapability,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
