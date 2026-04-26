package repository

import (
	"context"
	"fmt"
	"time"

	"ecox/internal/otlp"
	"ecox/pkg/logger"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// OTLPRepository handles idempotent writes for OTLP-derived graph data.
// It uses MERGE (not CREATE) so repeated exports of the same trace do not
// produce duplicate nodes or edges.
type OTLPRepository struct {
	Driver neo4j.DriverWithContext
	Log    logger.Logger
}

// EnsureSystem creates the observability system if it does not exist yet.
func (r *OTLPRepository) EnsureSystem(id, name string) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	now := time.Now()
	_, err := session.Run(ctx, `
		MERGE (s:System {id: $id})
		ON CREATE SET s.name = $name, s.type = 'observability',
		              s.createdAt = $now, s.updatedAt = $now
		ON MATCH  SET s.updatedAt = $now`,
		map[string]any{"id": id, "name": name, "now": now},
	)
	return err
}

// MergeNode upserts a node derived from OTLP data.
// Nodes are identified by their deterministic ID so re-ingesting the same
// trace is always idempotent.
func (r *OTLPRepository) MergeNode(n otlp.NodeUpsert) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		MERGE (n:Node {id: $id})
		ON CREATE SET n.name       = $name,
		              n.type       = $type,
		              n.systemId   = $systemId,
		              n.properties = $props,
		              n.createdAt  = $now,
		              n.updatedAt  = $now
		ON MATCH  SET n.updatedAt  = $now`,
		map[string]any{
			"id":       n.ID,
			"name":     n.Name,
			"type":     n.NodeType,
			"systemId": n.SystemID,
			"props":    n.PropsJSON,
			"now":      n.InsertedAt,
		},
	)
	return err
}

// MergeEdge upserts a relationship between two existing nodes.
// The edge type must be one of CONTAINS, CALLS or EXPOSES.
func (r *OTLPRepository) MergeEdge(e otlp.EdgeUpsert) error {
	ctx := context.Background()
	session := r.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	var query string
	switch e.EdgeType {
	case "CONTAINS":
		query = `MATCH (a:Node {id: $from}), (b:Node {id: $to}) MERGE (a)-[:CONTAINS]->(b)`
	case "CALLS":
		query = `MATCH (a:Node {id: $from}), (b:Node {id: $to}) MERGE (a)-[:CALLS]->(b)`
	case "EXPOSES":
		query = `MATCH (a:Node {id: $from}), (b:Node {id: $to}) MERGE (a)-[:EXPOSES]->(b)`
	default:
		return fmt.Errorf("unsupported edge type: %s", e.EdgeType)
	}

	_, err := session.Run(ctx, query, map[string]any{"from": e.FromID, "to": e.ToID})
	return err
}

// ApplyBatch writes all nodes and then all edges from a GraphBatch.
// Nodes are written first so that edge MATCHes always find both endpoints.
func (r *OTLPRepository) ApplyBatch(batch *otlp.GraphBatch) error {
	for _, n := range batch.Nodes {
		if err := r.MergeNode(n); err != nil {
			return fmt.Errorf("merge node %s: %w", n.ID, err)
		}
	}
	for _, e := range batch.Edges {
		if err := r.MergeEdge(e); err != nil {
			r.Log.Warn("merge edge failed (nodes may not exist yet)",
				"from", e.FromID, "to", e.ToID, "type", e.EdgeType, "err", err)
		}
	}
	return nil
}
