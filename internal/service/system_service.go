package service

import (
	"time"

	"ecox/internal/entity/system"
	"ecox/internal/repository"
	"ecox/pkg/apperror"
	"ecox/pkg/logger"
	"github.com/google/uuid"
)

type SystemService interface {
	Create(name string, t system.SystemType) (*system.System, error)
	Update(id string, name string) (*system.System, error)
	GetByID(id string) (*system.System, error)
	GetByType(t system.SystemType) ([]*system.System, error)
	Delete(id string) error
}

type SystemServiceImpl struct {
	repo repository.SystemRepositoryInterface
	log  logger.Logger
}

func NewSystemService(repo repository.SystemRepositoryInterface, log logger.Logger) SystemService {
	return &SystemServiceImpl{repo: repo, log: log}
}

func (s *SystemServiceImpl) Create(name string, t system.SystemType) (*system.System, error) {
	s.log.Debug("creating system", "name", name, "type", t)
	sys := &system.System{
		ID:        uuid.NewString(),
		Name:      name,
		Type:      t,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateSystem(sys); err != nil {
		s.log.Error("failed to create system", "err", err)
		return nil, apperror.Internal("failed to create system")
	}
	s.log.Info("system created", "id", sys.ID)
	return sys, nil
}

func (s *SystemServiceImpl) Update(id string, name string) (*system.System, error) {
	s.log.Debug("updating system", "id", id)
	sys, err := s.repo.GetSystemByID(id)
	if err != nil {
		s.log.Warn("system not found for update", "id", id, "err", err)
		return nil, apperror.NotFound("system not found")
	}
	sys.Name = name
	sys.UpdatedAt = time.Now()
	if err := s.repo.UpdateSystem(sys); err != nil {
		s.log.Error("failed to update system", "id", id, "err", err)
		return nil, apperror.Internal("failed to update system")
	}
	s.log.Info("system updated", "id", id)
	return sys, nil
}

func (s *SystemServiceImpl) GetByID(id string) (*system.System, error) {
	s.log.Debug("getting system", "id", id)
	sys, err := s.repo.GetSystemByID(id)
	if err != nil {
		s.log.Warn("system not found", "id", id, "err", err)
		return nil, apperror.NotFound("system not found")
	}
	return sys, nil
}

func (s *SystemServiceImpl) GetByType(t system.SystemType) ([]*system.System, error) {
	s.log.Debug("getting systems by type", "type", t)
	systems, err := s.repo.GetSystemsByType(t)
	if err != nil {
		s.log.Error("failed to get systems by type", "type", t, "err", err)
		return nil, apperror.Internal("failed to get systems")
	}
	return systems, nil
}

func (s *SystemServiceImpl) Delete(id string) error {
	s.log.Debug("deleting system", "id", id)
	if err := s.repo.DeleteSystem(id); err != nil {
		s.log.Error("failed to delete system", "id", id, "err", err)
		return apperror.Internal("failed to delete system")
	}
	s.log.Info("system deleted", "id", id)
	return nil
}
