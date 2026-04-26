package node

import "time"

const NodeTypeMetric NodeType = "metric"

type MetricProperties struct {
	MetricName string
	Unit       string
}

func (m *MetricProperties) NodeType() NodeType {
	return NodeTypeMetric
}

func NewMetricNode(name string, systemID string, props *MetricProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeMetric,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
