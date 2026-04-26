package job_test

import (
	"context"
	"testing"

	"ecox/internal/job"
	"ecox/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractJob_RunReturnsNil(t *testing.T) {
	log := &testutil.MockLogger{}
	j := job.NewExtractJob("https://github.com/org/repo", log)
	err := j.Run(context.Background())
	require.NoError(t, err)
}

func TestExtractJob_SourcePreserved(t *testing.T) {
	log := &testutil.MockLogger{}
	src := "path/to/file.go"
	j := job.NewExtractJob(src, log)
	ej, ok := j.(*job.ExtractJob)
	require.True(t, ok)
	assert.Equal(t, src, ej.Source)
}
