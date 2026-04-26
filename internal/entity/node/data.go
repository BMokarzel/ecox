package node

import "time"

const NodeTypeData NodeType = "data"

type DataProperties struct {
	Type        string
	NodeRef     string
	Description string
}

func (d *DataProperties) NodeType() NodeType {
	return NodeTypeData
}

func NewDataNode(name string, systemID string, props *DataProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeData,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
