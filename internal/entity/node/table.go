package node

import "time"

const NodeTypeTable NodeType = "table"

type TableProperties struct {
	Schema string
}

func (t *TableProperties) NodeType() NodeType {
	return NodeTypeTable
}

func NewTableNode(name string, systemID string, props *TableProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeTable,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
