package node

import "time"

const NodeTypeGateway NodeType = "gateway"

type GatewayProperties struct{}

func (g *GatewayProperties) NodeType() NodeType {
	return NodeTypeGateway
}

func NewGatewayNode(name string, systemID string, props *GatewayProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeGateway,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
