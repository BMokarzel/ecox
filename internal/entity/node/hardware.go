package node

import "time"

const NodeTypeHardware NodeType = "hardware"

type HardwareProperties struct{}

func (h *HardwareProperties) NodeType() NodeType {
	return NodeTypeHardware
}

func NewHardwareNode(name string, systemID string, props *HardwareProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeHardware,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
