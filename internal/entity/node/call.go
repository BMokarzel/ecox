package node

import "time"

const NodeTypeCall NodeType = "call"

type CallInput struct {
	Params  []Field
	Headers []Field
	Body    []Field
}

type CallProperties struct {
	Location NodeLocation
	Path     string
	Method   string
	Input    CallInput
}

func (c *CallProperties) NodeType() NodeType {
	return NodeTypeCall
}

func NewCallNode(name string, systemID string, props *CallProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCall,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
