package node

import "time"

const NodeTypeToggle NodeType = "toggle"

type ToggleProperties struct {
	Location NodeLocation
	Key      string
	Enabled  bool
}

func (t *ToggleProperties) NodeType() NodeType {
	return NodeTypeToggle
}

func NewToggleNode(name string, systemID string, props *ToggleProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeToggle,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
