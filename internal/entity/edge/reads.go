package edge

import "time"

const EdgeTypeReads EdgeType = "reads"

type ReadsProperties struct{}

func (r *ReadsProperties) EdgeType() EdgeType { return EdgeTypeReads }

func NewReadsEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeReads, Properties: &ReadsProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
