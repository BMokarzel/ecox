package node

import "time"

const NodeTypeScreen NodeType = "screen"

type ScreenProperties struct {
	Location    NodeLocation
	Route       string
	Description string
}

func (s *ScreenProperties) NodeType() NodeType {
	return NodeTypeScreen
}

func NewScreenNode(name string, systemID string, props *ScreenProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeScreen,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
