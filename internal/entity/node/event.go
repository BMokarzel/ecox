package node

import "time"

const NodeTypeEvent NodeType = "event"

type EventProperties struct {
	Topic string
}

func (e *EventProperties) NodeType() NodeType {
	return NodeTypeEvent
}

func NewEventNode(name string, systemID string, props *EventProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeEvent,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
