package node

import "time"

const NodeTypeNamespace NodeType = "namespace"

type NamespaceProperties struct{}

func (n *NamespaceProperties) NodeType() NodeType {
	return NodeTypeNamespace
}

func NewNamespaceNode(name string, systemID string, props *NamespaceProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeNamespace,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
