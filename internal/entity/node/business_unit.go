package node

import "time"

const NodeTypeBusinessUnit NodeType = "business_unit"

type BusinessUnitProperties struct {
	Objectives []string
	Goals      []string
}

func (b *BusinessUnitProperties) NodeType() NodeType {
	return NodeTypeBusinessUnit
}

func NewBusinessUnitNode(name string, systemID string, props *BusinessUnitProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeBusinessUnit,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
