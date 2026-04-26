package node

import "time"

const NodeTypeQueue NodeType = "queue"

type QueueProperties struct {
	Topic string
}

func (q *QueueProperties) NodeType() NodeType {
	return NodeTypeQueue
}

func NewQueueNode(name string, systemID string, props *QueueProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeQueue,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
