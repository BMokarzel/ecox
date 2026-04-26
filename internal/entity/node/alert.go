package node

import "time"

const NodeTypeAlert NodeType = "alert"

type AlertProperties struct {
	Severity string
}

func (a *AlertProperties) NodeType() NodeType {
	return NodeTypeAlert
}

func NewAlertNode(name string, systemID string, props *AlertProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeAlert,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
