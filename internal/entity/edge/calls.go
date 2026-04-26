package edge

import "time"

const EdgeTypeCalls EdgeType = "calls"

type CallsProperties struct{}

func (c *CallsProperties) EdgeType() EdgeType { return EdgeTypeCalls }

func NewCallsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeCalls, Properties: &CallsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
