package edge

import "time"

const EdgeTypeManages EdgeType = "manages"

type ManagesProperties struct{}

func (m *ManagesProperties) EdgeType() EdgeType { return EdgeTypeManages }

func NewManagesEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeManages, Properties: &ManagesProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
