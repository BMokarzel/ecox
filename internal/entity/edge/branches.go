package edge

import "time"

const EdgeTypeBranches EdgeType = "branches"

type BranchesProperties struct {
	Condition string
}

func (b *BranchesProperties) EdgeType() EdgeType { return EdgeTypeBranches }

func NewBranchesEdge(from, to string, props *BranchesProperties) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeBranches, Properties: props,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
