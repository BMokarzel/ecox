package node

import "time"

const NodeTypeModule NodeType = "module"

type ModuleProperties struct {
	Location NodeLocation
}

func (m *ModuleProperties) NodeType() NodeType {
	return NodeTypeModule
}

func NewModuleNode(name string, systemID string, props *ModuleProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeModule,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
