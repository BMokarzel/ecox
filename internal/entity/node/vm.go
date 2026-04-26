package node

import "time"

const NodeTypeVM NodeType = "vm"

type VMProperties struct {
	OS     string
	CPU    int
	Memory int
}

func (v *VMProperties) NodeType() NodeType {
	return NodeTypeVM
}

func NewVMNode(name string, systemID string, props *VMProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeVM,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
