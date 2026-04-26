package node

import "time"

const NodeTypeCrew NodeType = "crew"

type CrewProperties struct{}

func (c *CrewProperties) NodeType() NodeType {
	return NodeTypeCrew
}

func NewCrewNode(name string, systemID string, props *CrewProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCrew,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
