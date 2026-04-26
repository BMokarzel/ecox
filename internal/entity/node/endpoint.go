package node

import "time"

const NodeTypeEndpoint NodeType = "endpoint"

type EndpointRequest struct {
	Params  []Field
	Headers []Field
	Body    []Field
}

type EndpointResponse struct {
	StatusCode int
	Body       []Field
}

type EndpointProperties struct {
	Location NodeLocation
	Method   string
	Path     string
	Request  EndpointRequest
	Response EndpointResponse
}

func (e *EndpointProperties) NodeType() NodeType {
	return NodeTypeEndpoint
}

func NewEndpointNode(name string, systemID string, props *EndpointProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeEndpoint,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
