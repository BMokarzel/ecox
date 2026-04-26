package node

import "time"

const NodeTypeBackend NodeType = "backend"

type BackendProperties struct {
	Location NodeLocation
}

func (b *BackendProperties) NodeType() NodeType {
	return NodeTypeBackend
}

func NewBackendNode(name string, systemID string, props *BackendProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeBackend,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
