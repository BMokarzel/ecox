package e2e_test

import (
	"fmt"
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

func stubSystemE2E(id string) *system.System {
	return &system.System{
		ID:        id,
		Name:      "test-system",
		Type:      system.SystemTypeBackend,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func TestE2E_CreateSystem(t *testing.T) {
	s := stubSystemE2E("s-1")
	sysSvc := &testutil.MockSystemService{
		CreateFn: func(name string, t system.SystemType) (*system.System, error) { return s, nil },
	}
	srv := newServer(t, &testutil.MockNodeService{}, sysSvc)

	resp := postJSON(t, srv.URL+"/systems", map[string]any{
		"name": "test-system",
		"type": "backend",
	})
	defer resp.Body.Close()

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	body := decodeBody[dto.SystemResponse](t, resp.Body)
	assert.Equal(t, "s-1", body.ID)
	assert.Equal(t, "test-system", body.Name)
}

func TestE2E_GetSystem(t *testing.T) {
	s := stubSystemE2E("s-1")
	sysSvc := &testutil.MockSystemService{
		GetByIDFn: func(id string) (*system.System, error) { return s, nil },
	}
	srv := newServer(t, &testutil.MockNodeService{}, sysSvc)

	resp, err := http.Get(srv.URL + "/systems/s-1")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body := decodeBody[dto.SystemResponse](t, resp.Body)
	assert.Equal(t, "s-1", body.ID)
}

func TestE2E_GetSystem_NotFound(t *testing.T) {
	sysSvc := &testutil.MockSystemService{
		GetByIDFn: func(id string) (*system.System, error) { return nil, apperror.NotFound("system not found") },
	}
	srv := newServer(t, &testutil.MockNodeService{}, sysSvc)

	resp, err := http.Get(srv.URL + "/systems/missing")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestE2E_UpdateSystem(t *testing.T) {
	updated := stubSystemE2E("s-1")
	updated.Name = "updated-system"
	sysSvc := &testutil.MockSystemService{
		UpdateFn: func(id string, name string) (*system.System, error) { return updated, nil },
	}
	srv := newServer(t, &testutil.MockNodeService{}, sysSvc)

	resp := putJSON(t, fmt.Sprintf("%s/systems/s-1", srv.URL), map[string]any{"name": "updated-system"})
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body := decodeBody[dto.SystemResponse](t, resp.Body)
	assert.Equal(t, "updated-system", body.Name)
}

func TestE2E_DeleteSystem(t *testing.T) {
	sysSvc := &testutil.MockSystemService{
		DeleteFn: func(id string) error { return nil },
	}
	srv := newServer(t, &testutil.MockNodeService{}, sysSvc)

	resp := deleteReq(t, fmt.Sprintf("%s/systems/s-1", srv.URL))
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
