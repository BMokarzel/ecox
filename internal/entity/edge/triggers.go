package edge

import "time"

const EdgeTypeTriggers EdgeType = "triggers"

type TriggersProperties struct {
	Condition string
}

func (t *TriggersProperties) EdgeType() EdgeType { return EdgeTypeTriggers }

func NewTriggersEdge(from, to string, props *TriggersProperties) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeTriggers, Properties: props,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
