package node

import "time"

const NodeTypeDatabase NodeType = "database"

type DatabaseProperties struct {
	Engine string
}

func (d *DatabaseProperties) NodeType() NodeType {
	return NodeTypeDatabase
}

func NewDatabaseNode(name string, systemID string, props *DatabaseProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeDatabase,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
