package node

import "time"

const NodeTypeSchema NodeType = "schema"

type SchemaProperties struct{}

func (s *SchemaProperties) NodeType() NodeType {
	return NodeTypeSchema
}

func NewSchemaNode(name string, systemID string, props *SchemaProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeSchema,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
