package node

import "time"

const NodeTypeCluster NodeType = "cluster"

type ClusterProperties struct {
	Provider string
}

func (c *ClusterProperties) NodeType() NodeType {
	return NodeTypeCluster
}

func NewClusterNode(name string, systemID string, props *ClusterProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCluster,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
