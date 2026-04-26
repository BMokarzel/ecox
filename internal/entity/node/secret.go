package node

import "time"

const NodeTypeSecret NodeType = "secret"

type SecretProperties struct {
	Location NodeLocation
	Key      string
}

func (s *SecretProperties) NodeType() NodeType {
	return NodeTypeSecret
}

func NewSecretNode(name string, systemID string, props *SecretProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeSecret,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
