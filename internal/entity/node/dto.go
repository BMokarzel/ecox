package node

import "time"

const NodeTypeDTO NodeType = "dto"

type DTOProperties struct {
	Location    NodeLocation
	Description string
	Fields      []Field
	DataRef     string
}

func (d *DTOProperties) NodeType() NodeType {
	return NodeTypeDTO
}

func NewDTONode(name string, systemID string, props *DTOProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeDTO,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
