package node

import "time"

const NodeTypeNetwork NodeType = "network"

type NetworkProperties struct {
	CIDR string
}

func (n *NetworkProperties) NodeType() NodeType {
	return NodeTypeNetwork
}

func NewNetworkNode(name string, systemID string, props *NetworkProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeNetwork,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
