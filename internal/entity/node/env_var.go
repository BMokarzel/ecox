package node

import "time"

const NodeTypeEnvVar NodeType = "env_var"

type EnvVarProperties struct {
	Location NodeLocation
	Key      string
}

func (e *EnvVarProperties) NodeType() NodeType {
	return NodeTypeEnvVar
}

func NewEnvVarNode(name string, systemID string, props *EnvVarProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeEnvVar,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
