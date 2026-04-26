package edge

import "time"

const EdgeTypeRunsOn EdgeType = "runs_on"

type RunsOnProperties struct{}

func (r *RunsOnProperties) EdgeType() EdgeType { return EdgeTypeRunsOn }

func NewRunsOnEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeRunsOn, Properties: &RunsOnProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
