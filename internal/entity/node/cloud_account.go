package node

import "time"

const NodeTypeCloudAccount NodeType = "cloud_account"

type CloudAccountProperties struct {
	AccountID string
}

func (c *CloudAccountProperties) NodeType() NodeType {
	return NodeTypeCloudAccount
}

func NewCloudAccountNode(name string, systemID string, props *CloudAccountProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCloudAccount,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
