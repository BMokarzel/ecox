package dto

import (
	"encoding/json"
	"time"

	"ecox/internal/entity/node"
)

type CreateNodeRequest struct {
	Name       string          `json:"name"`
	Type       node.NodeType   `json:"type"`
	SystemID   string          `json:"systemId"`
	Properties json.RawMessage `json:"properties"`
}

type UpdateNodeRequest struct {
	Name       string          `json:"name"`
	Type       node.NodeType   `json:"type"`
	Properties json.RawMessage `json:"properties"`
}

type NodeResponse struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Type       string          `json:"type"`
	SystemID   string          `json:"systemId"`
	Properties json.RawMessage `json:"properties"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

type ExtractRequest struct {
	Source string `json:"source"`
}

func NodeToResponse(n *node.Node) (*NodeResponse, error) {
	props, err := json.Marshal(n.Properties)
	if err != nil {
		return nil, err
	}
	return &NodeResponse{
		ID:         n.ID,
		Name:       n.Name,
		Type:       string(n.Type),
		SystemID:   n.SystemID,
		Properties: props,
		CreatedAt:  n.CreatedAt,
		UpdatedAt:  n.UpdatedAt,
	}, nil
}
