package edge

import "time"

const EdgeTypeContains EdgeType = "contains"

type ContainsProperties struct{}

func (c *ContainsProperties) EdgeType() EdgeType { return EdgeTypeContains }

func NewContainsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeContains, Properties: &ContainsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
