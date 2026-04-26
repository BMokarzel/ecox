package service

import (
	"fmt"
	"time"

	"ecox/internal/entity/user"
	"ecox/internal/repository"
	"ecox/pkg/apperror"
	"ecox/pkg/logger"
	"ecox/pkg/mailer"

	"github.com/google/uuid"
)

type UserService interface {
	Create(name, email string, role user.Role, permissions []string) (*user.User, error)
	GetByID(id string) (*user.User, error)
	Update(id, name string, role user.Role, permissions []string) (*user.User, error)
	GetByVerificationToken(token string) (*user.User, error)
}

type UserServiceImpl struct {
	repo    repository.UserRepositoryInterface
	mailer  *mailer.Mailer
	baseURL string
	log     logger.Logger
}

func NewUserService(
	repo repository.UserRepositoryInterface,
	m *mailer.Mailer,
	baseURL string,
	log logger.Logger,
) UserService {
	return &UserServiceImpl{repo: repo, mailer: m, baseURL: baseURL, log: log}
}

func (s *UserServiceImpl) Create(name, email string, role user.Role, permissions []string) (*user.User, error) {
	s.log.Debug("creating user", "email", email)

	token := uuid.NewString()
	now := time.Now()
	u := &user.User{
		ID:                uuid.NewString(),
		Name:              name,
		Email:             email,
		Role:              role,
		Permissions:       permissions,
		VerificationToken: &token,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.Create(u); err != nil {
		s.log.Error("failed to create user", "err", err)
		return nil, apperror.Internal("failed to create user")
	}

	verificationLink := fmt.Sprintf("%s/%s", s.baseURL, token)
	body := fmt.Sprintf("Olá %s,\n\nSeu acesso foi criado. Defina sua senha acessando o link:\n%s\n", name, verificationLink)
	if err := s.mailer.Send(email, "Ative sua conta", body); err != nil {
		s.log.Warn("failed to send verification email", "email", email, "err", err)
	}

	s.log.Info("user created", "id", u.ID)
	return u, nil
}

func (s *UserServiceImpl) GetByID(id string) (*user.User, error) {
	s.log.Debug("getting user", "id", id)
	u, err := s.repo.GetByID(id)
	if err != nil {
		s.log.Warn("user not found", "id", id, "err", err)
		return nil, apperror.NotFound("user not found")
	}
	return u, nil
}

func (s *UserServiceImpl) Update(id, name string, role user.Role, permissions []string) (*user.User, error) {
	s.log.Debug("updating user", "id", id)
	u, err := s.repo.GetByID(id)
	if err != nil {
		s.log.Warn("user not found for update", "id", id, "err", err)
		return nil, apperror.NotFound("user not found")
	}
	u.Name = name
	u.Role = role
	u.Permissions = permissions
	u.UpdatedAt = time.Now()
	if err := s.repo.Update(u); err != nil {
		s.log.Error("failed to update user", "id", id, "err", err)
		return nil, apperror.Internal("failed to update user")
	}
	s.log.Info("user updated", "id", id)
	return u, nil
}

func (s *UserServiceImpl) GetByVerificationToken(token string) (*user.User, error) {
	u, err := s.repo.GetByVerificationToken(token)
	if err != nil {
		return nil, apperror.NotFound("invalid or expired token")
	}
	if u.VerifiedAt != nil {
		return nil, apperror.BadRequest("token already used")
	}
	return u, nil
}
