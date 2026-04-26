package edge

import "time"

const EdgeTypeInvokes EdgeType = "invokes"

type InvokesProperties struct{}

func (i *InvokesProperties) EdgeType() EdgeType { return EdgeTypeInvokes }

func NewInvokesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeInvokes, Properties: &InvokesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
