package node

import "time"

const NodeTypeCloudEnv NodeType = "cloud_env"

type CloudEnvProperties struct {
	EnvName string
}

func (c *CloudEnvProperties) NodeType() NodeType {
	return NodeTypeCloudEnv
}

func NewCloudEnvNode(name string, systemID string, props *CloudEnvProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCloudEnv,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
