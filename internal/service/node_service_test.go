package service_test

import (
	"errors"
	"testing"

	"ecox/internal/entity/node"
	"ecox/internal/service"
	"ecox/internal/testutil"
	"ecox/pkg/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newNodeSvc(repo *testutil.MockNodeRepository) service.NodeService {
	return service.NewNodeService(repo, &testutil.MockLogger{})
}

func TestNodeService_Create_Success(t *testing.T) {
	repo := &testutil.MockNodeRepository{
		CreateNodeFn: func(n *node.Node) error { return nil },
	}
	svc := newNodeSvc(repo)

	n, err := svc.Create("api", node.NodeTypeEndpoint, "sys-1", nil)
	require.NoError(t, err)
	assert.Equal(t, "api", n.Name)
	assert.Equal(t, node.NodeTypeEndpoint, n.Type)
	assert.Equal(t, "sys-1", n.SystemID)
	assert.NotEmpty(t, n.ID)
	assert.False(t, n.CreatedAt.IsZero())
}

func TestNodeService_Create_RepoError(t *testing.T) {
	repo := &testutil.MockNodeRepository{
		CreateNodeFn: func(n *node.Node) error { return errors.New("db error") },
	}
	svc := newNodeSvc(repo)

	_, err := svc.Create("api", node.NodeTypeEndpoint, "sys-1", nil)
	require.Error(t, err)
	assert.True(t, apperror.IsInternal(err))
}

func TestNodeService_GetByID_Found(t *testing.T) {
	expected := &node.Node{ID: "abc", Name: "svc"}
	repo := &testutil.MockNodeRepository{
		GetNodeByIDFn: func(id string) (*node.Node, error) { return expected, nil },
	}
	svc := newNodeSvc(repo)

	n, err := svc.GetByID("abc")
	require.NoError(t, err)
	assert.Equal(t, expected, n)
}

func TestNodeService_GetByID_NotFound(t *testing.T) {
	repo := &testutil.MockNodeRepository{
		GetNodeByIDFn: func(id string) (*node.Node, error) { return nil, errors.New("not found") },
	}
	svc := newNodeSvc(repo)

	_, err := svc.GetByID("abc")
	require.Error(t, err)
	assert.True(t, apperror.IsNotFound(err))
}

func TestNodeService_Update_Success(t *testing.T) {
	existing := &node.Node{ID: "abc", Name: "old"}
	repo := &testutil.MockNodeRepository{
		GetNodeByIDFn: func(id string) (*node.Node, error) { return existing, nil },
		UpdateNodeFn:  func(n *node.Node) error { return nil },
	}
	svc := newNodeSvc(repo)

	n, err := svc.Update("abc", "new", nil)
	require.NoError(t, err)
	assert.Equal(t, "new", n.Name)
}

func TestNodeService_Update_NotFound(t *testing.T) {
	repo := &testutil.MockNodeRepository{
		GetNodeByIDFn: func(id string) (*node.Node, error) { return nil, errors.New("not found") },
	}
	svc := newNodeSvc(repo)

	_, err := svc.Update("abc", "new", nil)
	require.Error(t, err)
	assert.True(t, apperror.IsNotFound(err))
}

func TestNodeService_Update_RepoError(t *testing.T) {
	existing := &node.Node{ID: "abc", Name: "old"}
	repo := &testutil.MockNodeRepository{
		GetNodeByIDFn: func(id string) (*node.Node, error) { return existing, nil },
		UpdateNodeFn:  func(n *node.Node) error { return errors.New("db error") },
	}
	svc := newNodeSvc(repo)

	_, err := svc.Update("abc", "new", nil)
	require.Error(t, err)
	assert.True(t, apperror.IsInternal(err))
}

func TestNodeService_GetBySystemID_Success(t *testing.T) {
	nodes := []*node.Node{{ID: "1"}, {ID: "2"}}
	repo := &testutil.MockNodeRepository{
		GetNodesBySystemIDFn: func(systemID string) ([]*node.Node, error) { return nodes, nil },
	}
	svc := newNodeSvc(repo)

	result, err := svc.GetBySystemID("sys-1")
	require.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestNodeService_GetBySystemID_RepoError(t *testing.T) {
	repo := &testutil.MockNodeRepository{
		GetNodesBySystemIDFn: func(systemID string) ([]*node.Node, error) {
			return nil, errors.New("db error")
		},
	}
	svc := newNodeSvc(repo)

	_, err := svc.GetBySystemID("sys-1")
	require.Error(t, err)
	assert.True(t, apperror.IsInternal(err))
}

func TestNodeService_Delete_Success(t *testing.T) {
	repo := &testutil.MockNodeRepository{
		DeleteNodeFn: func(id string) error { return nil },
	}
	svc := newNodeSvc(repo)
	assert.NoError(t, svc.Delete("abc"))
}

func TestNodeService_Delete_RepoError(t *testing.T) {
	repo := &testutil.MockNodeRepository{
		DeleteNodeFn: func(id string) error { return errors.New("db error") },
	}
	svc := newNodeSvc(repo)

	err := svc.Delete("abc")
	require.Error(t, err)
	assert.True(t, apperror.IsInternal(err))
}
