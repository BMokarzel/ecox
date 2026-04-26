package service

import (
	"time"

	"ecox/internal/entity/node"
	"ecox/internal/repository"
	"ecox/pkg/apperror"
	"ecox/pkg/logger"
	"github.com/google/uuid"
)

type NodeService interface {
	Create(name string, t node.NodeType, systemID string, props node.NodeProperties) (*node.Node, error)
	Update(id string, name string, props node.NodeProperties) (*node.Node, error)
	GetByID(id string) (*node.Node, error)
	GetBySystemID(systemID string) ([]*node.Node, error)
	Delete(id string) error
}

type NodeServiceImpl struct {
	repo repository.NodeRepositoryInterface
	log  logger.Logger
}

func NewNodeService(repo repository.NodeRepositoryInterface, log logger.Logger) NodeService {
	return &NodeServiceImpl{repo: repo, log: log}
}

func (s *NodeServiceImpl) Create(name string, t node.NodeType, systemID string, props node.NodeProperties) (*node.Node, error) {
	s.log.Debug("creating node", "name", name, "type", t, "systemID", systemID)
	n := &node.Node{
		ID:         uuid.NewString(),
		Name:       name,
		Type:       t,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.repo.CreateNode(n); err != nil {
		s.log.Error("failed to create node", "err", err)
		return nil, apperror.Internal("failed to create node")
	}
	s.log.Info("node created", "id", n.ID)
	return n, nil
}

func (s *NodeServiceImpl) Update(id string, name string, props node.NodeProperties) (*node.Node, error) {
	s.log.Debug("updating node", "id", id)
	n, err := s.repo.GetNodeByID(id)
	if err != nil {
		s.log.Warn("node not found for update", "id", id, "err", err)
		return nil, apperror.NotFound("node not found")
	}
	n.Name = name
	n.Properties = props
	n.UpdatedAt = time.Now()
	if err := s.repo.UpdateNode(n); err != nil {
		s.log.Error("failed to update node", "id", id, "err", err)
		return nil, apperror.Internal("failed to update node")
	}
	s.log.Info("node updated", "id", id)
	return n, nil
}

func (s *NodeServiceImpl) GetByID(id string) (*node.Node, error) {
	s.log.Debug("getting node", "id", id)
	n, err := s.repo.GetNodeByID(id)
	if err != nil {
		s.log.Warn("node not found", "id", id, "err", err)
		return nil, apperror.NotFound("node not found")
	}
	return n, nil
}

func (s *NodeServiceImpl) GetBySystemID(systemID string) ([]*node.Node, error) {
	s.log.Debug("getting nodes by system", "systemID", systemID)
	nodes, err := s.repo.GetNodesBySystemID(systemID)
	if err != nil {
		s.log.Error("failed to get nodes by system", "systemID", systemID, "err", err)
		return nil, apperror.Internal("failed to get nodes")
	}
	return nodes, nil
}

func (s *NodeServiceImpl) Delete(id string) error {
	s.log.Debug("deleting node", "id", id)
	if err := s.repo.DeleteNode(id); err != nil {
		s.log.Error("failed to delete node", "id", id, "err", err)
		return apperror.Internal("failed to delete node")
	}
	s.log.Info("node deleted", "id", id)
	return nil
}
