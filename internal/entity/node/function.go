package node

import "time"

const NodeTypeFunction NodeType = "function"

type FunctionProperties struct {
	Location NodeLocation
	Params   []Field
	Returns  []Field
}

func (f *FunctionProperties) NodeType() NodeType {
	return NodeTypeFunction
}

func NewFunctionNode(name string, systemID string, props *FunctionProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeFunction,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
