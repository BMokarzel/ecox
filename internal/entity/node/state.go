package node

import "time"

const NodeTypeState NodeType = "state"

type StateProperties struct {
	Location      NodeLocation
	StateManager  string
	Possibilities []string
}

func (s *StateProperties) NodeType() NodeType {
	return NodeTypeState
}

func NewStateNode(name string, systemID string, props *StateProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeState,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
