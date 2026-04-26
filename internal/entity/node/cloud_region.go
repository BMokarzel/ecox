package node

import "time"

const NodeTypeCloudRegion NodeType = "cloud_region"

type CloudRegionProperties struct {
	Region string
}

func (c *CloudRegionProperties) NodeType() NodeType {
	return NodeTypeCloudRegion
}

func NewCloudRegionNode(name string, systemID string, props *CloudRegionProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCloudRegion,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
