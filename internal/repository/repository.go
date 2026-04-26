package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"ecox/internal/entity/node"
	"ecox/pkg/logger"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type NodeRepositoryInterface interface {
	CreateNode(n *node.Node) error
	UpdateNode(n *node.Node) error
	GetNodeByID(id string) (*node.Node, error)
	GetNodesBySystemID(systemID string) ([]*node.Node, error)
	DeleteNode(id string) error
}

type NodeRepository struct {
	Driver neo4j.DriverWithContext
	Log    logger.Logger
}

func (r *NodeRepository) CreateNode(n *node.Node) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	props, err := json.Marshal(n.Properties)
	if err != nil {
		return fmt.Errorf("marshal properties: %w", err)
	}

	_, err = session.Run(ctx,
		`CREATE (n:Node {
			id: $id, name: $name, type: $type,
			systemId: $systemId, properties: $properties,
			createdAt: $createdAt, updatedAt: $updatedAt
		})`,
		map[string]any{
			"id":         n.ID,
			"name":       n.Name,
			"type":       string(n.Type),
			"systemId":   n.SystemID,
			"properties": string(props),
			"createdAt":  n.CreatedAt,
			"updatedAt":  n.UpdatedAt,
		},
	)
	return err
}

func (r *NodeRepository) UpdateNode(n *node.Node) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	props, err := json.Marshal(n.Properties)
	if err != nil {
		return fmt.Errorf("marshal properties: %w", err)
	}

	_, err = session.Run(ctx,
		`MATCH (n:Node {id: $id})
		 SET n.name = $name, n.properties = $properties, n.updatedAt = $updatedAt`,
		map[string]any{
			"id":         n.ID,
			"name":       n.Name,
			"properties": string(props),
			"updatedAt":  n.UpdatedAt,
		},
	)
	return err
}

func (r *NodeRepository) GetNodeByID(id string) (*node.Node, error) {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx,
		`MATCH (n:Node {id: $id}) RETURN n`,
		map[string]any{"id": id},
	)
	if err != nil {
		return nil, err
	}

	if result.Next(ctx) {
		return recordToNode(result.Record())
	}
	return nil, fmt.Errorf("not found")
}

func (r *NodeRepository) GetNodesBySystemID(systemID string) ([]*node.Node, error) {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx,
		`MATCH (n:Node {systemId: $systemId}) RETURN n`,
		map[string]any{"systemId": systemID},
	)
	if err != nil {
		return nil, err
	}

	var nodes []*node.Node
	for result.Next(ctx) {
		n, err := recordToNode(result.Record())
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, result.Err()
}

func (r *NodeRepository) DeleteNode(id string) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx,
		`MATCH (n:Node {id: $id}) DETACH DELETE n`,
		map[string]any{"id": id},
	)
	return err
}

func recordToNode(record *neo4j.Record) (*node.Node, error) {
	raw, _, err := neo4j.GetRecordValue[neo4j.Node](record, "n")
	if err != nil {
		return nil, err
	}
	props := raw.Props

	nodeType := node.NodeType(props["type"].(string))
	propsJSON := []byte(props["properties"].(string))
	decoded, err := node.DecodeProperties(nodeType, propsJSON)
	if err != nil {
		return nil, err
	}

	n := &node.Node{
		ID:         props["id"].(string),
		Name:       props["name"].(string),
		Type:       nodeType,
		SystemID:   props["systemId"].(string),
		Properties: decoded,
	}

	if v, ok := props["createdAt"]; ok {
		if t, ok := v.(neo4j.LocalDateTime); ok {
			n.CreatedAt = t.Time()
		}
	}
	if v, ok := props["updatedAt"]; ok {
		if t, ok := v.(neo4j.LocalDateTime); ok {
			n.UpdatedAt = t.Time()
		}
	}

	return n, nil
}
