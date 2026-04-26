package edge

import "time"

const EdgeTypeConnectedTo EdgeType = "connected_to"

type ConnectedToProperties struct{}

func (c *ConnectedToProperties) EdgeType() EdgeType { return EdgeTypeConnectedTo }

func NewConnectedToEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeConnectedTo, Properties: &ConnectedToProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
