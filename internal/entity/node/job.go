package node

import "time"

const NodeTypeJob NodeType = "job"

type JobProperties struct {
	Location NodeLocation
	Schedule string
}

func (j *JobProperties) NodeType() NodeType {
	return NodeTypeJob
}

func NewJobNode(name string, systemID string, props *JobProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeJob,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
