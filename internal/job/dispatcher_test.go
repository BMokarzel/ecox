package job_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"ecox/internal/job"
	"ecox/internal/testutil"
	"github.com/stretchr/testify/assert"
)

type recordingJob struct {
	mu      sync.Mutex
	ran     bool
	runErr  error
}

func (j *recordingJob) Run(_ context.Context) error {
	j.mu.Lock()
	j.ran = true
	j.mu.Unlock()
	return j.runErr
}

func TestDispatch_JobExecuted(t *testing.T) {
	log := &testutil.MockLogger{}
	d := job.NewChannelDispatcher(10, log)
	d.Start(context.Background())

	j := &recordingJob{}
	d.Dispatch(j)

	assert.Eventually(t, func() bool {
		j.mu.Lock()
		defer j.mu.Unlock()
		return j.ran
	}, time.Second, 10*time.Millisecond)
}

func TestDispatch_QueueFull_NoPanic(t *testing.T) {
	log := &testutil.MockLogger{}
	d := job.NewChannelDispatcher(0, log)
	// Do not Start — queue size 0, send must not block or panic
	assert.NotPanics(t, func() {
		d.Dispatch(&recordingJob{})
	})
}

func TestDispatch_ContextCancel_StopsWorker(t *testing.T) {
	log := &testutil.MockLogger{}
	d := job.NewChannelDispatcher(10, log)
	ctx, cancel := context.WithCancel(context.Background())
	d.Start(ctx)
	cancel()
	// Give the goroutine time to stop; dispatching after cancel should not panic
	time.Sleep(20 * time.Millisecond)
	assert.NotPanics(t, func() {
		d.Dispatch(&recordingJob{})
	})
}

func TestDispatch_MultipleJobs(t *testing.T) {
	log := &testutil.MockLogger{}
	d := job.NewChannelDispatcher(10, log)
	d.Start(context.Background())

	const n = 5
	jobs := make([]*recordingJob, n)
	for i := range jobs {
		jobs[i] = &recordingJob{}
		d.Dispatch(jobs[i])
	}

	assert.Eventually(t, func() bool {
		for _, j := range jobs {
			j.mu.Lock()
			ran := j.ran
			j.mu.Unlock()
			if !ran {
				return false
			}
		}
		return true
	}, time.Second, 10*time.Millisecond)
}
