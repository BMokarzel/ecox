package controller_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ecox/internal/controller"
	"ecox/internal/controller/dto"
	"ecox/internal/entity/node"
	"ecox/internal/testutil"
	"ecox/pkg/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHandler(nodeSvc *testutil.MockNodeService, sysSvc *testutil.MockSystemService, disp *testutil.MockDispatcher) http.Handler {
	return controller.New(nodeSvc, sysSvc, nil, nil, "", disp, &testutil.MockLogger{})
}

func stubNode() *node.Node {
	return &node.Node{
		ID:        "node-1",
		Name:      "my-node",
		Type:      node.NodeTypeEndpoint,
		SystemID:  "sys-1",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func do(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}


// --- GET /nodes/{id} ---

func TestGetNodeByID_OK(t *testing.T) {
	n := stubNode()
	nodeSvc := &testutil.MockNodeService{
		GetByIDFn: func(id string) (*node.Node, error) { return n, nil },
	}
	h := newHandler(nodeSvc, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodGet, "/nodes/node-1", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.NodeResponse
	require.NoError(t, decodeJSON(t, w, &resp))
	assert.Equal(t, "node-1", resp.ID)
	assert.Equal(t, "my-node", resp.Name)
}

func TestGetNodeByID_NotFound(t *testing.T) {
	nodeSvc := &testutil.MockNodeService{
		GetByIDFn: func(id string) (*node.Node, error) { return nil, apperror.NotFound("node not found") },
	}
	h := newHandler(nodeSvc, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodGet, "/nodes/missing", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- GET /nodes?systemId=xxx ---

func TestGetNodesBySystem_OK(t *testing.T) {
	nodes := []*node.Node{stubNode()}
	nodeSvc := &testutil.MockNodeService{
		GetBySystemIDFn: func(systemID string) ([]*node.Node, error) { return nodes, nil },
	}
	h := newHandler(nodeSvc, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodGet, "/nodes?systemId=sys-1", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp []dto.NodeResponse
	require.NoError(t, decodeJSON(t, w, &resp))
	assert.Len(t, resp, 1)
}

// --- POST /nodes ---

func TestCreateNode_OK(t *testing.T) {
	n := stubNode()
	nodeSvc := &testutil.MockNodeService{
		CreateFn: func(name string, t node.NodeType, systemID string, props node.NodeProperties) (*node.Node, error) {
			return n, nil
		},
	}
	h := newHandler(nodeSvc, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	body := map[string]any{
		"name":     "my-node",
		"type":     "endpoint",
		"systemId": "sys-1",
		"properties": map[string]any{
			"method": "GET",
			"path":   "/health",
		},
	}
	w := do(t, h, http.MethodPost, "/nodes", body)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateNode_BadBody(t *testing.T) {
	h := newHandler(&testutil.MockNodeService{}, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	req := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- PUT /nodes/{id} ---

func TestUpdateNode_OK(t *testing.T) {
	n := stubNode()
	nodeSvc := &testutil.MockNodeService{
		UpdateFn: func(id string, name string, props node.NodeProperties) (*node.Node, error) {
			return n, nil
		},
	}
	h := newHandler(nodeSvc, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	body := map[string]any{
		"name": "updated",
		"type": "endpoint",
		"properties": map[string]any{
			"method": "GET",
			"path":   "/health",
		},
	}
	w := do(t, h, http.MethodPut, "/nodes/node-1", body)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateNode_NotFound(t *testing.T) {
	nodeSvc := &testutil.MockNodeService{
		UpdateFn: func(id string, name string, props node.NodeProperties) (*node.Node, error) {
			return nil, apperror.NotFound("node not found")
		},
	}
	h := newHandler(nodeSvc, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	body := map[string]any{"name": "x", "type": "endpoint", "properties": map[string]any{"method": "GET", "path": "/"}}
	w := do(t, h, http.MethodPut, "/nodes/missing", body)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- DELETE /nodes/{id} ---

func TestDeleteNode_OK(t *testing.T) {
	nodeSvc := &testutil.MockNodeService{
		DeleteFn: func(id string) error { return nil },
	}
	h := newHandler(nodeSvc, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodDelete, "/nodes/node-1", nil)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

// --- POST /nodes/extract ---

func TestExtractNode_OK(t *testing.T) {
	disp := &testutil.MockDispatcher{}
	h := newHandler(&testutil.MockNodeService{}, &testutil.MockSystemService{}, disp)

	w := do(t, h, http.MethodPost, "/nodes/extract", map[string]any{"source": "https://github.com/org/repo"})
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Len(t, disp.Jobs, 1)
}

func TestExtractNode_MissingSource(t *testing.T) {
	h := newHandler(&testutil.MockNodeService{}, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	w := do(t, h, http.MethodPost, "/nodes/extract", map[string]any{"source": ""})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestExtractNode_BadBody(t *testing.T) {
	h := newHandler(&testutil.MockNodeService{}, &testutil.MockSystemService{}, &testutil.MockDispatcher{})

	req := httptest.NewRequest(http.MethodPost, "/nodes/extract", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
