package edge

import "time"

type EdgeType string

type EdgeProperties interface {
	EdgeType() EdgeType
}

type Edge struct {
	ID         string
	From       string
	To         string
	Type       EdgeType
	Properties EdgeProperties
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
