package node

import "time"

const NodeTypeUseCase NodeType = "use_case"

type UseCaseProperties struct {
	Location NodeLocation
}

func (u *UseCaseProperties) NodeType() NodeType {
	return NodeTypeUseCase
}

func NewUseCaseNode(name string, systemID string, props *UseCaseProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeUseCase,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
