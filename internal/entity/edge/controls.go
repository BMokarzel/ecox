package edge

import "time"

const EdgeTypeControls EdgeType = "controls"

type ControlsProperties struct{}

func (c *ControlsProperties) EdgeType() EdgeType { return EdgeTypeControls }

func NewControlsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeControls, Properties: &ControlsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
