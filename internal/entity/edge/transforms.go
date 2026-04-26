package edge

import "time"

const EdgeTypeTransforms EdgeType = "transforms"

type TransformsProperties struct{}

func (t *TransformsProperties) EdgeType() EdgeType { return EdgeTypeTransforms }

func NewTransformsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeTransforms, Properties: &TransformsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
