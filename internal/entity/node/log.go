package node

import "time"

const NodeTypeLog NodeType = "log"

type LogProperties struct {
	Level string
}

func (l *LogProperties) NodeType() NodeType {
	return NodeTypeLog
}

func NewLogNode(name string, systemID string, props *LogProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeLog,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
