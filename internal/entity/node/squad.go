package node

import "time"

const NodeTypeSquad NodeType = "squad"

type SquadProperties struct{}

func (s *SquadProperties) NodeType() NodeType {
	return NodeTypeSquad
}

func NewSquadNode(name string, systemID string, props *SquadProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeSquad,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
