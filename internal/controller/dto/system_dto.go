package dto

import (
	"time"

	"ecox/internal/entity/system"
)

type CreateSystemRequest struct {
	Name string            `json:"name"`
	Type system.SystemType `json:"type"`
}

type UpdateSystemRequest struct {
	Name string `json:"name"`
}

type SystemResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func SystemToResponse(s *system.System) *SystemResponse {
	return &SystemResponse{
		ID:        s.ID,
		Name:      s.Name,
		Type:      string(s.Type),
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
