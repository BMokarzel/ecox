package edge

import "time"

const EdgeTypeWrites EdgeType = "writes"

type WritesProperties struct{}

func (w *WritesProperties) EdgeType() EdgeType { return EdgeTypeWrites }

func NewWritesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeWrites, Properties: &WritesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
