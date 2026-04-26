package edge

import "time"

const EdgeTypeDispatches EdgeType = "dispatches"

type DispatchesProperties struct{}

func (d *DispatchesProperties) EdgeType() EdgeType { return EdgeTypeDispatches }

func NewDispatchesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeDispatches, Properties: &DispatchesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
