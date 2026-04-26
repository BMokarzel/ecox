package service_test

import (
	"errors"
	"testing"

	"ecox/internal/entity/system"
	"ecox/internal/service"
	"ecox/internal/testutil"
	"ecox/pkg/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newSystemSvc(repo *testutil.MockSystemRepository) service.SystemService {
	return service.NewSystemService(repo, &testutil.MockLogger{})
}

func TestSystemService_Create_Success(t *testing.T) {
	repo := &testutil.MockSystemRepository{
		CreateSystemFn: func(s *system.System) error { return nil },
	}
	svc := newSystemSvc(repo)

	s, err := svc.Create("platform", system.SystemTypeBackend)
	require.NoError(t, err)
	assert.Equal(t, "platform", s.Name)
	assert.Equal(t, system.SystemTypeBackend, s.Type)
	assert.NotEmpty(t, s.ID)
	assert.False(t, s.CreatedAt.IsZero())
}

func TestSystemService_Create_RepoError(t *testing.T) {
	repo := &testutil.MockSystemRepository{
		CreateSystemFn: func(s *system.System) error { return errors.New("db error") },
	}
	svc := newSystemSvc(repo)

	_, err := svc.Create("platform", system.SystemTypeBackend)
	require.Error(t, err)
	assert.True(t, apperror.IsInternal(err))
}

func TestSystemService_GetByID_Found(t *testing.T) {
	expected := &system.System{ID: "abc", Name: "platform"}
	repo := &testutil.MockSystemRepository{
		GetSystemByIDFn: func(id string) (*system.System, error) { return expected, nil },
	}
	svc := newSystemSvc(repo)

	s, err := svc.GetByID("abc")
	require.NoError(t, err)
	assert.Equal(t, expected, s)
}

func TestSystemService_GetByID_NotFound(t *testing.T) {
	repo := &testutil.MockSystemRepository{
		GetSystemByIDFn: func(id string) (*system.System, error) { return nil, errors.New("not found") },
	}
	svc := newSystemSvc(repo)

	_, err := svc.GetByID("abc")
	require.Error(t, err)
	assert.True(t, apperror.IsNotFound(err))
}

func TestSystemService_Update_Success(t *testing.T) {
	existing := &system.System{ID: "abc", Name: "old"}
	repo := &testutil.MockSystemRepository{
		GetSystemByIDFn: func(id string) (*system.System, error) { return existing, nil },
		UpdateSystemFn:  func(s *system.System) error { return nil },
	}
	svc := newSystemSvc(repo)

	s, err := svc.Update("abc", "new")
	require.NoError(t, err)
	assert.Equal(t, "new", s.Name)
}

func TestSystemService_Update_NotFound(t *testing.T) {
	repo := &testutil.MockSystemRepository{
		GetSystemByIDFn: func(id string) (*system.System, error) { return nil, errors.New("not found") },
	}
	svc := newSystemSvc(repo)

	_, err := svc.Update("abc", "new")
	require.Error(t, err)
	assert.True(t, apperror.IsNotFound(err))
}

func TestSystemService_Update_RepoError(t *testing.T) {
	existing := &system.System{ID: "abc", Name: "old"}
	repo := &testutil.MockSystemRepository{
		GetSystemByIDFn: func(id string) (*system.System, error) { return existing, nil },
		UpdateSystemFn:  func(s *system.System) error { return errors.New("db error") },
	}
	svc := newSystemSvc(repo)

	_, err := svc.Update("abc", "new")
	require.Error(t, err)
	assert.True(t, apperror.IsInternal(err))
}

func TestSystemService_GetByType_Success(t *testing.T) {
	systems := []*system.System{{ID: "1"}, {ID: "2"}}
	repo := &testutil.MockSystemRepository{
		GetSystemsByTypeFn: func(t system.SystemType) ([]*system.System, error) { return systems, nil },
	}
	svc := newSystemSvc(repo)

	result, err := svc.GetByType(system.SystemTypeBackend)
	require.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestSystemService_Delete_Success(t *testing.T) {
	repo := &testutil.MockSystemRepository{
		DeleteSystemFn: func(id string) error { return nil },
	}
	svc := newSystemSvc(repo)
	assert.NoError(t, svc.Delete("abc"))
}

func TestSystemService_Delete_RepoError(t *testing.T) {
	repo := &testutil.MockSystemRepository{
		DeleteSystemFn: func(id string) error { return errors.New("db error") },
	}
	svc := newSystemSvc(repo)

	err := svc.Delete("abc")
	require.Error(t, err)
	assert.True(t, apperror.IsInternal(err))
}
