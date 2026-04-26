package node

import "time"

const NodeTypeFeature NodeType = "feature"

type FeatureProperties struct{}

func (f *FeatureProperties) NodeType() NodeType {
	return NodeTypeFeature
}

func NewFeatureNode(name string, systemID string, props *FeatureProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeFeature,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
