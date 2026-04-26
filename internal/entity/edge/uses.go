package edge

import "time"

const EdgeTypeUses EdgeType = "uses"

type UsesProperties struct{}

func (u *UsesProperties) EdgeType() EdgeType { return EdgeTypeUses }

func NewUsesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeUses, Properties: &UsesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
