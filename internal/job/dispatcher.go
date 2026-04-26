package job

import (
	"context"

	"ecox/pkg/logger"
)

type Dispatcher interface {
	Dispatch(job Job)
}

type ChannelDispatcher struct {
	queue chan Job
	log   logger.Logger
}

func NewChannelDispatcher(bufferSize int, log logger.Logger) *ChannelDispatcher {
	return &ChannelDispatcher{
		queue: make(chan Job, bufferSize),
		log:   log,
	}
}

func (d *ChannelDispatcher) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case j := <-d.queue:
				go func(j Job) {
					if err := j.Run(ctx); err != nil {
						d.log.Error("job failed", "err", err)
					}
				}(j)
			case <-ctx.Done():
				d.log.Info("dispatcher stopped")
				return
			}
		}
	}()
}

func (d *ChannelDispatcher) Dispatch(job Job) {
	select {
	case d.queue <- job:
	default:
		d.log.Warn("dispatcher queue full, job dropped")
	}
}
