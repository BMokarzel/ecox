package service

import (
	"time"

	"ecox/internal/entity/password"
	"ecox/internal/repository"
	"ecox/pkg/apperror"
	"ecox/pkg/crypto"
	"ecox/pkg/jwtutil"
	"ecox/pkg/logger"

	"github.com/google/uuid"
)

type AuthService interface {
	// SetPassword activates the account identified by token, hashes the password,
	// and returns a signed JWT.
	SetPassword(token, rawPassword string) (string, error)

	// Login verifies email/password and returns a signed JWT.
	Login(email, rawPassword string) (string, error)
}

type AuthServiceImpl struct {
	userRepo     repository.UserRepositoryInterface
	passwordRepo repository.PasswordRepositoryInterface
	jwtSecret    string
	jwtExpHours  int
	pepper       string
	log          logger.Logger
}

func NewAuthService(
	userRepo repository.UserRepositoryInterface,
	passwordRepo repository.PasswordRepositoryInterface,
	jwtSecret string,
	jwtExpHours int,
	pepper string,
	log logger.Logger,
) AuthService {
	return &AuthServiceImpl{
		userRepo:     userRepo,
		passwordRepo: passwordRepo,
		jwtSecret:    jwtSecret,
		jwtExpHours:  jwtExpHours,
		pepper:       pepper,
		log:          log,
	}
}

func (s *AuthServiceImpl) SetPassword(token, rawPassword string) (string, error) {
	s.log.Debug("setting password via verification token")

	u, err := s.userRepo.GetByVerificationToken(token)
	if err != nil {
		return "", apperror.BadRequest("invalid or expired token")
	}
	if u.VerifiedAt != nil {
		return "", apperror.BadRequest("token already used")
	}

	hash, err := crypto.HashPassword(rawPassword, s.pepper)
	if err != nil {
		s.log.Error("failed to hash password", "err", err)
		return "", apperror.Internal("failed to set password")
	}

	now := time.Now()
	p := &password.Password{
		ID:        uuid.NewString(),
		UserID:    u.ID,
		Hash:      hash,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.passwordRepo.Upsert(p); err != nil {
		s.log.Error("failed to store password", "userID", u.ID, "err", err)
		return "", apperror.Internal("failed to set password")
	}

	if err := s.userRepo.MarkVerified(u.ID); err != nil {
		s.log.Error("failed to mark user as verified", "userID", u.ID, "err", err)
		return "", apperror.Internal("failed to activate account")
	}

	s.log.Info("account activated", "userID", u.ID)
	return s.issueToken(u.ID, u.Email, string(u.Role), u.Permissions)
}

func (s *AuthServiceImpl) Login(email, rawPassword string) (string, error) {
	s.log.Debug("login attempt", "email", email)

	u, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return "", apperror.Unauthorized("invalid credentials")
	}
	if u.VerifiedAt == nil {
		return "", apperror.Unauthorized("account not activated")
	}

	p, err := s.passwordRepo.GetByUserID(u.ID)
	if err != nil {
		s.log.Error("password record not found for verified user", "userID", u.ID)
		return "", apperror.Internal("authentication error")
	}

	ok, err := crypto.VerifyPassword(rawPassword, s.pepper, p.Hash)
	if err != nil {
		s.log.Error("password verification error", "err", err)
		return "", apperror.Internal("authentication error")
	}
	if !ok {
		return "", apperror.Unauthorized("invalid credentials")
	}

	s.log.Info("user logged in", "userID", u.ID)
	return s.issueToken(u.ID, u.Email, string(u.Role), u.Permissions)
}

func (s *AuthServiceImpl) issueToken(userID, email, role string, permissions []string) (string, error) {
	t, err := jwtutil.Generate(userID, email, role, permissions, s.jwtSecret, s.jwtExpHours)
	if err != nil {
		s.log.Error("failed to generate jwt", "err", err)
		return "", apperror.Internal("failed to generate token")
	}
	return t, nil
}
