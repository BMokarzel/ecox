package node

import "time"

const NodeTypeProduct NodeType = "product"

type ProductProperties struct{}

func (p *ProductProperties) NodeType() NodeType {
	return NodeTypeProduct
}

func NewProductNode(name string, systemID string, props *ProductProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeProduct,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
