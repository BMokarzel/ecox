package edge

import "time"

const EdgeTypeAsync EdgeType = "async"

type AsyncProperties struct{}

func (a *AsyncProperties) EdgeType() EdgeType { return EdgeTypeAsync }

func NewAsyncEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeAsync, Properties: &AsyncProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
