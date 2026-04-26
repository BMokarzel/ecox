package edge

import "time"

const EdgeTypeNext EdgeType = "next"

type NextProperties struct {
	Order int
}

func (n *NextProperties) EdgeType() EdgeType { return EdgeTypeNext }

func NewNextEdge(from, to string, props *NextProperties) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeNext, Properties: props,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
