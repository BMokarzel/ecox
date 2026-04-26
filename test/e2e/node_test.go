package e2e_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"ecox/internal/controller/dto"
	"ecox/internal/entity/node"
	"ecox/internal/testutil"
	"ecox/pkg/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stubNodeE2E(id string) *node.Node {
	return &node.Node{
		ID:        id,
		Name:      "test-node",
		Type:      node.NodeTypeEndpoint,
		SystemID:  "sys-1",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func TestE2E_CreateNode(t *testing.T) {
	n := stubNodeE2E("n-1")
	nodeSvc := &testutil.MockNodeService{
		CreateFn: func(name string, t node.NodeType, systemID string, props node.NodeProperties) (*node.Node, error) {
			return n, nil
		},
	}
	srv := newServer(t, nodeSvc, &testutil.MockSystemService{})

	resp := postJSON(t, srv.URL+"/nodes", map[string]any{
		"name":       "test-node",
		"type":       "endpoint",
		"systemId":   "sys-1",
		"properties": map[string]any{"method": "GET", "path": "/health"},
	})
	defer resp.Body.Close()

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	body := decodeBody[dto.NodeResponse](t, resp.Body)
	assert.Equal(t, "n-1", body.ID)
	assert.Equal(t, "test-node", body.Name)
}

func TestE2E_GetNode(t *testing.T) {
	n := stubNodeE2E("n-1")
	nodeSvc := &testutil.MockNodeService{
		GetByIDFn: func(id string) (*node.Node, error) { return n, nil },
	}
	srv := newServer(t, nodeSvc, &testutil.MockSystemService{})

	resp, err := http.Get(srv.URL + "/nodes/n-1")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body := decodeBody[dto.NodeResponse](t, resp.Body)
	assert.Equal(t, "n-1", body.ID)
}

func TestE2E_GetNode_NotFound(t *testing.T) {
	nodeSvc := &testutil.MockNodeService{
		GetByIDFn: func(id string) (*node.Node, error) { return nil, apperror.NotFound("node not found") },
	}
	srv := newServer(t, nodeSvc, &testutil.MockSystemService{})

	resp, err := http.Get(srv.URL + "/nodes/missing")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestE2E_UpdateNode(t *testing.T) {
	updated := stubNodeE2E("n-1")
	updated.Name = "updated-node"
	nodeSvc := &testutil.MockNodeService{
		UpdateFn: func(id string, name string, props node.NodeProperties) (*node.Node, error) {
			return updated, nil
		},
	}
	srv := newServer(t, nodeSvc, &testutil.MockSystemService{})

	resp := putJSON(t, fmt.Sprintf("%s/nodes/n-1", srv.URL), map[string]any{
		"name":       "updated-node",
		"type":       "endpoint",
		"properties": map[string]any{"method": "GET", "path": "/health"},
	})
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body := decodeBody[dto.NodeResponse](t, resp.Body)
	assert.Equal(t, "updated-node", body.Name)
}

func TestE2E_DeleteNode(t *testing.T) {
	nodeSvc := &testutil.MockNodeService{
		DeleteFn: func(id string) error { return nil },
	}
	srv := newServer(t, nodeSvc, &testutil.MockSystemService{})

	resp := deleteReq(t, fmt.Sprintf("%s/nodes/n-1", srv.URL))
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestE2E_ExtractNode(t *testing.T) {
	srv := newServer(t, &testutil.MockNodeService{}, &testutil.MockSystemService{})

	resp := postJSON(t, srv.URL+"/nodes/extract", map[string]any{
		"source": "https://github.com/org/repo",
	})
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestE2E_ExtractNode_MissingSource(t *testing.T) {
	srv := newServer(t, &testutil.MockNodeService{}, &testutil.MockSystemService{})

	resp := postJSON(t, srv.URL+"/nodes/extract", map[string]any{"source": ""})
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
