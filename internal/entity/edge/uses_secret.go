package edge

import "time"

const EdgeTypeUsesSecret EdgeType = "uses_secret"

type UsesSecretProperties struct{}

func (u *UsesSecretProperties) EdgeType() EdgeType { return EdgeTypeUsesSecret }

func NewUsesSecretEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeUsesSecret, Properties: &UsesSecretProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
