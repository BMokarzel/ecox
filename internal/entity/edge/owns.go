package edge

import "time"

const EdgeTypeOwns EdgeType = "owns"

type OwnsProperties struct{}

func (o *OwnsProperties) EdgeType() EdgeType { return EdgeTypeOwns }

func NewOwnsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeOwns, Properties: &OwnsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
