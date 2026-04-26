package node

import "time"

const NodeTypeTeam NodeType = "team"

type TeamProperties struct{}

func (t *TeamProperties) NodeType() NodeType {
	return NodeTypeTeam
}

func NewTeamNode(name string, systemID string, props *TeamProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeTeam,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
