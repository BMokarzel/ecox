package node

import "time"

const NodeTypeFirewall NodeType = "firewall"

type FirewallProperties struct{}

func (f *FirewallProperties) NodeType() NodeType {
	return NodeTypeFirewall
}

func NewFirewallNode(name string, systemID string, props *FirewallProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeFirewall,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
