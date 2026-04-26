package node

import "time"

type NodeType string

type Node struct {
	ID         string
	Name       string
	Type       NodeType
	SystemID   string
	Properties NodeProperties
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
