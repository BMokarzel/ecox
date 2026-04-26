package node

import "time"

const NodeTypePerson NodeType = "person"

type PersonProperties struct {
	Role string
}

func (p *PersonProperties) NodeType() NodeType {
	return NodeTypePerson
}

func NewPersonNode(name string, systemID string, props *PersonProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypePerson,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
