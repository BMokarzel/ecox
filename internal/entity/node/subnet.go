package node

import "time"

const NodeTypeSubnet NodeType = "subnet"

type SubnetProperties struct {
	CIDR string
}

func (s *SubnetProperties) NodeType() NodeType {
	return NodeTypeSubnet
}

func NewSubnetNode(name string, systemID string, props *SubnetProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeSubnet,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
