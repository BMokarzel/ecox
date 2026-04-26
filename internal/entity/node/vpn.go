package node

import "time"

const NodeTypeVPN NodeType = "vpn"

type VPNProperties struct{}

func (v *VPNProperties) NodeType() NodeType {
	return NodeTypeVPN
}

func NewVPNNode(name string, systemID string, props *VPNProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeVPN,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
