package edge

import "time"

const EdgeTypeConfigures EdgeType = "configures"

type ConfiguresProperties struct{}

func (c *ConfiguresProperties) EdgeType() EdgeType { return EdgeTypeConfigures }

func NewConfiguresEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeConfigures, Properties: &ConfiguresProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
