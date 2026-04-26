package node

import "time"

const NodeTypeApp NodeType = "app"

type AppProperties struct {
	Location NodeLocation
	Platform string
}

func (a *AppProperties) NodeType() NodeType {
	return NodeTypeApp
}

func NewAppNode(name string, systemID string, props *AppProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeApp,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
