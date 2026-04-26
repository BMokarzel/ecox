package node

import "time"

const NodeTypeLoadBalancer NodeType = "load_balancer"

type LoadBalancerProperties struct {
	Algorithm string
}

func (l *LoadBalancerProperties) NodeType() NodeType {
	return NodeTypeLoadBalancer
}

func NewLoadBalancerNode(name string, systemID string, props *LoadBalancerProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeLoadBalancer,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
