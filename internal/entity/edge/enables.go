package edge

import "time"

const EdgeTypeEnables EdgeType = "enables"

type EnablesProperties struct{}

func (e *EnablesProperties) EdgeType() EdgeType { return EdgeTypeEnables }

func NewEnablesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeEnables, Properties: &EnablesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
