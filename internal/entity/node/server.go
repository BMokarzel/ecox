package node

import "time"

const NodeTypeServer NodeType = "server"

type ServerProperties struct {
	OS     string
	CPU    int
	Memory int
}

func (s *ServerProperties) NodeType() NodeType {
	return NodeTypeServer
}

func NewServerNode(name string, systemID string, props *ServerProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeServer,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
