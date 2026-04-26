package node

import "time"

const NodeTypeColumn NodeType = "column"

type ColumnProperties struct {
	DataType string
	Nullable bool
}

func (c *ColumnProperties) NodeType() NodeType {
	return NodeTypeColumn
}

func NewColumnNode(name string, systemID string, props *ColumnProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeColumn,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
