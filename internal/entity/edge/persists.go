package edge

import "time"

const EdgeTypePersists EdgeType = "persists"

type PersistsProperties struct{}

func (p *PersistsProperties) EdgeType() EdgeType { return EdgeTypePersists }

func NewPersistsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypePersists, Properties: &PersistsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
