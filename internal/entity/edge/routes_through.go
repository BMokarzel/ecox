package edge

import "time"

const EdgeTypeRoutesThrough EdgeType = "routes_through"

type RoutesThroughProperties struct{}

func (r *RoutesThroughProperties) EdgeType() EdgeType { return EdgeTypeRoutesThrough }

func NewRoutesThroughEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeRoutesThrough, Properties: &RoutesThroughProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
