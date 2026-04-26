package edge

import "time"

const EdgeTypeLoops EdgeType = "loops"

type LoopsProperties struct {
	Condition string
}

func (l *LoopsProperties) EdgeType() EdgeType { return EdgeTypeLoops }

func NewLoopsEdge(from, to string, props *LoopsProperties) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeLoops, Properties: props,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
