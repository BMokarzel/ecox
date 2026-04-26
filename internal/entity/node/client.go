package node

import "time"

const NodeTypeClient NodeType = "client"

type ClientProperties struct {
	Type string
}

func (c *ClientProperties) NodeType() NodeType {
	return NodeTypeClient
}

func NewClientNode(name string, systemID string, props *ClientProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeClient,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
