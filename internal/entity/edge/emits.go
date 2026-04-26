package edge

import "time"

const EdgeTypeEmits EdgeType = "emits"

type EmitsProperties struct{}

func (e *EmitsProperties) EdgeType() EdgeType { return EdgeTypeEmits }

func NewEmitsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeEmits, Properties: &EmitsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
