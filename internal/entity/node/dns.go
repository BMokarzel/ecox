package node

import "time"

const NodeTypeDNS NodeType = "dns"

type DNSProperties struct {
	Domain string
}

func (d *DNSProperties) NodeType() NodeType {
	return NodeTypeDNS
}

func NewDNSNode(name string, systemID string, props *DNSProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeDNS,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
