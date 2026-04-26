package edge

import "time"

const EdgeTypeExposes EdgeType = "exposes"

type ExposesProperties struct{}

func (e *ExposesProperties) EdgeType() EdgeType { return EdgeTypeExposes }

func NewExposesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeExposes, Properties: &ExposesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
