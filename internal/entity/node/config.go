package node

import "time"

const NodeTypeConfig NodeType = "config"

type ConfigProperties struct {
	Location NodeLocation
	Key      string
	Value    string
}

func (c *ConfigProperties) NodeType() NodeType {
	return NodeTypeConfig
}

func NewConfigNode(name string, systemID string, props *ConfigProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeConfig,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
