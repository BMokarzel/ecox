package node

import "time"

const NodeTypeDevice NodeType = "device"

type DeviceProperties struct {
	DeviceType string
}

func (d *DeviceProperties) NodeType() NodeType {
	return NodeTypeDevice
}

func NewDeviceNode(name string, systemID string, props *DeviceProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeDevice,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
