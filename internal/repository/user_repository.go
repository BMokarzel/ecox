package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ecox/internal/entity/user"
	"ecox/pkg/logger"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepositoryInterface interface {
	Create(u *user.User) error
	GetByID(id string) (*user.User, error)
	GetByEmail(email string) (*user.User, error)
	GetByVerificationToken(token string) (*user.User, error)
	Update(u *user.User) error
	MarkVerified(id string) error
}

type UserRepository struct {
	Pool *pgxpool.Pool
	Log  logger.Logger
}

func (r *UserRepository) Create(u *user.User) error {
	ctx := context.Background()
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO users (id, name, email, role, permissions, verification_token, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		u.ID, u.Name, u.Email, string(u.Role), u.Permissions,
		u.VerificationToken, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *UserRepository) GetByID(id string) (*user.User, error) {
	ctx := context.Background()
	row := r.Pool.QueryRow(ctx, `
		SELECT id, name, email, role, permissions, verification_token, verified_at, created_at, updated_at
		FROM users WHERE id = $1`, id)
	return scanUser(row)
}

func (r *UserRepository) GetByEmail(email string) (*user.User, error) {
	ctx := context.Background()
	row := r.Pool.QueryRow(ctx, `
		SELECT id, name, email, role, permissions, verification_token, verified_at, created_at, updated_at
		FROM users WHERE email = $1`, email)
	return scanUser(row)
}

func (r *UserRepository) GetByVerificationToken(token string) (*user.User, error) {
	ctx := context.Background()
	row := r.Pool.QueryRow(ctx, `
		SELECT id, name, email, role, permissions, verification_token, verified_at, created_at, updated_at
		FROM users WHERE verification_token = $1`, token)
	return scanUser(row)
}

func (r *UserRepository) Update(u *user.User) error {
	ctx := context.Background()
	_, err := r.Pool.Exec(ctx, `
		UPDATE users SET name = $1, role = $2, permissions = $3, updated_at = $4
		WHERE id = $5`,
		u.Name, string(u.Role), u.Permissions, u.UpdatedAt, u.ID,
	)
	return err
}

func (r *UserRepository) MarkVerified(id string) error {
	ctx := context.Background()
	now := time.Now()
	_, err := r.Pool.Exec(ctx, `
		UPDATE users SET verified_at = $1, verification_token = NULL, updated_at = $1
		WHERE id = $2`, now, id)
	return err
}

func scanUser(row pgx.Row) (*user.User, error) {
	var u user.User
	var role string
	var verificationToken *string
	var verifiedAt *time.Time

	err := row.Scan(
		&u.ID, &u.Name, &u.Email, &role, &u.Permissions,
		&verificationToken, &verifiedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("not found")
		}
		return nil, err
	}

	u.Role = user.Role(role)
	u.VerificationToken = verificationToken
	u.VerifiedAt = verifiedAt
	return &u, nil
}
