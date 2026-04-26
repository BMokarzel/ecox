package edge

import "time"

const EdgeTypeOwnsService EdgeType = "owns_service"

type OwnsServiceProperties struct{}

func (o *OwnsServiceProperties) EdgeType() EdgeType { return EdgeTypeOwnsService }

func NewOwnsServiceEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeOwnsService, Properties: &OwnsServiceProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
