package node

import "time"

const NodeTypeUIEvent NodeType = "ui_event"

type UIEventProperties struct {
	Location  NodeLocation
	EventName string
	Input     []Field
}

func (u *UIEventProperties) NodeType() NodeType {
	return NodeTypeUIEvent
}

func NewUIEventNode(name string, systemID string, props *UIEventProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeUIEvent,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
