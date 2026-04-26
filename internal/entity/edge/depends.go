package edge

import "time"

const EdgeTypeDepends EdgeType = "depends"

type DependsProperties struct{}

func (d *DependsProperties) EdgeType() EdgeType { return EdgeTypeDepends }

func NewDependsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeDepends, Properties: &DependsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
