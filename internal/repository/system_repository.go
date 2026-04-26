package repository

import (
	"context"
	"fmt"

	"ecox/internal/entity/system"
	"ecox/pkg/logger"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type SystemRepositoryInterface interface {
	CreateSystem(s *system.System) error
	UpdateSystem(s *system.System) error
	GetSystemByID(id string) (*system.System, error)
	GetSystemsByType(t system.SystemType) ([]*system.System, error)
	DeleteSystem(id string) error
}

type SystemRepository struct {
	Driver neo4j.DriverWithContext
	Log    logger.Logger
}

func (r *SystemRepository) CreateSystem(s *system.System) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx,
		`CREATE (s:System {
			id: $id, name: $name, type: $type,
			createdAt: $createdAt, updatedAt: $updatedAt
		})`,
		map[string]any{
			"id":        s.ID,
			"name":      s.Name,
			"type":      string(s.Type),
			"createdAt": s.CreatedAt,
			"updatedAt": s.UpdatedAt,
		},
	)
	return err
}

func (r *SystemRepository) UpdateSystem(s *system.System) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx,
		`MATCH (s:System {id: $id})
		 SET s.name = $name, s.updatedAt = $updatedAt`,
		map[string]any{
			"id":        s.ID,
			"name":      s.Name,
			"updatedAt": s.UpdatedAt,
		},
	)
	return err
}

func (r *SystemRepository) GetSystemByID(id string) (*system.System, error) {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx,
		`MATCH (s:System {id: $id}) RETURN s`,
		map[string]any{"id": id},
	)
	if err != nil {
		return nil, err
	}

	if result.Next(ctx) {
		return recordToSystem(result.Record())
	}
	return nil, fmt.Errorf("not found")
}

func (r *SystemRepository) GetSystemsByType(t system.SystemType) ([]*system.System, error) {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx,
		`MATCH (s:System {type: $type}) RETURN s`,
		map[string]any{"type": string(t)},
	)
	if err != nil {
		return nil, err
	}

	var systems []*system.System
	for result.Next(ctx) {
		s, err := recordToSystem(result.Record())
		if err != nil {
			return nil, err
		}
		systems = append(systems, s)
	}
	return systems, result.Err()
}

func (r *SystemRepository) DeleteSystem(id string) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx,
		`MATCH (s:System {id: $id}) DETACH DELETE s`,
		map[string]any{"id": id},
	)
	return err
}

func recordToSystem(record *neo4j.Record) (*system.System, error) {
	raw, _, err := neo4j.GetRecordValue[neo4j.Node](record, "s")
	if err != nil {
		return nil, err
	}
	props := raw.Props

	s := &system.System{
		ID:   props["id"].(string),
		Name: props["name"].(string),
		Type: system.SystemType(props["type"].(string)),
	}

	if v, ok := props["createdAt"]; ok {
		if t, ok := v.(neo4j.LocalDateTime); ok {
			s.CreatedAt = t.Time()
		}
	}
	if v, ok := props["updatedAt"]; ok {
		if t, ok := v.(neo4j.LocalDateTime); ok {
			s.UpdatedAt = t.Time()
		}
	}

	return s, nil
}
