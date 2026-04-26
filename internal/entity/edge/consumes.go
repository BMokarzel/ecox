package edge

import "time"

const EdgeTypeConsumes EdgeType = "consumes"

type ConsumesProperties struct{}

func (c *ConsumesProperties) EdgeType() EdgeType { return EdgeTypeConsumes }

func NewConsumesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeConsumes, Properties: &ConsumesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
