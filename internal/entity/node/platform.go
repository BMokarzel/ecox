package node

import "time"

const NodeTypePlatform NodeType = "platform"

type PlatformProperties struct{}

func (p *PlatformProperties) NodeType() NodeType {
	return NodeTypePlatform
}

func NewPlatformNode(name string, systemID string, props *PlatformProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypePlatform,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
