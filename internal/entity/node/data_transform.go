package node

import "time"

const NodeTypeDataTransform NodeType = "data_transform"

type DataTransformProperties struct {
	Location NodeLocation
}

func (d *DataTransformProperties) NodeType() NodeType {
	return NodeTypeDataTransform
}

func NewDataTransformNode(name string, systemID string, props *DataTransformProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeDataTransform,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
