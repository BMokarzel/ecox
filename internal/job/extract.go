package job

import (
	"context"

	"ecox/pkg/logger"
)

type ExtractJob struct {
	Source string
	log    logger.Logger
}

func NewExtractJob(source string, log logger.Logger) Job {
	return &ExtractJob{Source: source, log: log}
}

func (j *ExtractJob) Run(ctx context.Context) error {
	j.log.Info("extract job started", "source", j.Source)
	// TODO: implement extraction logic
	j.log.Info("extract job done", "source", j.Source)
	return nil
}
