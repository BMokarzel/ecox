package node

import "time"

const NodeTypeEntity NodeType = "entity"

type EntityProperties struct {
	Location NodeLocation
}

func (e *EntityProperties) NodeType() NodeType {
	return NodeTypeEntity
}

func NewEntityNode(name string, systemID string, props *EntityProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeEntity,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
