package edge

import "time"

const EdgeTypePartOf EdgeType = "part_of"

type PartOfProperties struct{}

func (p *PartOfProperties) EdgeType() EdgeType { return EdgeTypePartOf }

func NewPartOfEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypePartOf, Properties: &PartOfProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
