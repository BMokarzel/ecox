package edge

import "time"

const EdgeTypeSecuredBy EdgeType = "secured_by"

type SecuredByProperties struct{}

func (s *SecuredByProperties) EdgeType() EdgeType { return EdgeTypeSecuredBy }

func NewSecuredByEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeSecuredBy, Properties: &SecuredByProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
