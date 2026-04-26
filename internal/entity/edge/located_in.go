package edge

import "time"

const EdgeTypeLocatedIn EdgeType = "located_in"

type LocatedInProperties struct{}

func (l *LocatedInProperties) EdgeType() EdgeType { return EdgeTypeLocatedIn }

func NewLocatedInEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeLocatedIn, Properties: &LocatedInProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
