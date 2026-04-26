package controller_test

import (
	"net/http"
	"testing"
	"time"

	"ecox/internal/controller/dto"
	"ecox/internal/entity/system"
	"ecox/internal/testutil"
	"ecox/pkg/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stubSystem() *system.System {
	return &system.System{
		ID:        "sys-1",
		Name:      "my-system",
		Type:      system.SystemTypeBackend,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// --- GET /systems/{id} ---

func TestGetSystemByID_OK(t *testing.T) {
	s := stubSystem()
	sysSvc := &testutil.MockSystemService{
		GetByIDFn: func(id string) (*system.System, error) { return s, nil },
	}
	h := newHandler(&testutil.MockNodeService{}, sysSvc, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodGet, "/systems/sys-1", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.SystemResponse
	require.NoError(t, decodeJSON(t, w, &resp))
	assert.Equal(t, "sys-1", resp.ID)
	assert.Equal(t, "my-system", resp.Name)
}

func TestGetSystemByID_NotFound(t *testing.T) {
	sysSvc := &testutil.MockSystemService{
		GetByIDFn: func(id string) (*system.System, error) { return nil, apperror.NotFound("system not found") },
	}
	h := newHandler(&testutil.MockNodeService{}, sysSvc, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodGet, "/systems/missing", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- GET /systems?type=xxx ---

func TestGetSystemsByType_OK(t *testing.T) {
	systems := []*system.System{stubSystem()}
	sysSvc := &testutil.MockSystemService{
		GetByTypeFn: func(t system.SystemType) ([]*system.System, error) { return systems, nil },
	}
	h := newHandler(&testutil.MockNodeService{}, sysSvc, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodGet, "/systems?type=backend", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp []dto.SystemResponse
	require.NoError(t, decodeJSON(t, w, &resp))
	assert.Len(t, resp, 1)
}

// --- POST /systems ---

func TestCreateSystem_OK(t *testing.T) {
	s := stubSystem()
	sysSvc := &testutil.MockSystemService{
		CreateFn: func(name string, t system.SystemType) (*system.System, error) { return s, nil },
	}
	h := newHandler(&testutil.MockNodeService{}, sysSvc, &testutil.MockDispatcher{})

	body := map[string]any{"name": "my-system", "type": "backend"}
	w := do(t, h, http.MethodPost, "/systems", body)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateSystem_BadBody(t *testing.T) {
	h := newHandler(&testutil.MockNodeService{}, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	req := newBadBodyRequest(http.MethodPost, "/systems")
	w := recordRequest(h, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- PUT /systems/{id} ---

func TestUpdateSystem_OK(t *testing.T) {
	s := stubSystem()
	sysSvc := &testutil.MockSystemService{
		UpdateFn: func(id string, name string) (*system.System, error) { return s, nil },
	}
	h := newHandler(&testutil.MockNodeService{}, sysSvc, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodPut, "/systems/sys-1", map[string]any{"name": "updated"})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateSystem_NotFound(t *testing.T) {
	sysSvc := &testutil.MockSystemService{
		UpdateFn: func(id string, name string) (*system.System, error) {
			return nil, apperror.NotFound("system not found")
		},
	}
	h := newHandler(&testutil.MockNodeService{}, sysSvc, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodPut, "/systems/missing", map[string]any{"name": "x"})
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- DELETE /systems/{id} ---

func TestDeleteSystem_OK(t *testing.T) {
	sysSvc := &testutil.MockSystemService{
		DeleteFn: func(id string) error { return nil },
	}
	h := newHandler(&testutil.MockNodeService{}, sysSvc, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodDelete, "/systems/sys-1", nil)
	assert.Equal(t, http.StatusNoContent, w.Code)
}
