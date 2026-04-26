package node

import "time"

const NodeTypeService NodeType = "service"

type ServiceProperties struct {
	Location NodeLocation
	Port     int
}

func (s *ServiceProperties) NodeType() NodeType {
	return NodeTypeService
}

func NewServiceNode(name string, systemID string, props *ServiceProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeService,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
