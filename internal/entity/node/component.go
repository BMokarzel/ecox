package node

import "time"

const NodeTypeComponent NodeType = "component"

type ComponentProperties struct {
	Location      NodeLocation
	ComponentType string
	Triggers      []string
}

func (c *ComponentProperties) NodeType() NodeType {
	return NodeTypeComponent
}

func NewComponentNode(name string, systemID string, props *ComponentProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeComponent,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
