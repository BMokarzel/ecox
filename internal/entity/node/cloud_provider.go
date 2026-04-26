package node

import "time"

const NodeTypeCloudProvider NodeType = "cloud_provider"

type CloudProviderProperties struct {
	Provider string
}

func (c *CloudProviderProperties) NodeType() NodeType {
	return NodeTypeCloudProvider
}

func NewCloudProviderNode(name string, systemID string, props *CloudProviderProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCloudProvider,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
