package job

import (
	"context"

	"ecox/internal/otlp"
	"ecox/internal/repository"
	"ecox/pkg/logger"

	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

// IngestTraceJob processes a batch of OTLP ResourceSpans asynchronously,
// transforming them into graph nodes and edges stored in Neo4j.
type IngestTraceJob struct {
	resourceSpans []*tracepb.ResourceSpans
	repo          *repository.OTLPRepository
	systemID      string
	log           logger.Logger
}

func NewIngestTraceJob(
	resourceSpans []*tracepb.ResourceSpans,
	repo *repository.OTLPRepository,
	systemID string,
	log logger.Logger,
) Job {
	return &IngestTraceJob{
		resourceSpans: resourceSpans,
		repo:          repo,
		systemID:      systemID,
		log:           log,
	}
}

func (j *IngestTraceJob) Run(_ context.Context) error {
	batch := otlp.Transform(j.resourceSpans, j.systemID)
	j.log.Debug("ingesting otlp batch",
		"nodes", len(batch.Nodes), "edges", len(batch.Edges))

	if err := j.repo.ApplyBatch(batch); err != nil {
		j.log.Error("failed to apply otlp batch", "err", err)
		return err
	}

	j.log.Info("otlp batch ingested",
		"nodes", len(batch.Nodes), "edges", len(batch.Edges))
	return nil
}
