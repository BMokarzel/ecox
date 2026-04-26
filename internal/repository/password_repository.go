package repository

import (
	"context"
	"fmt"

	"ecox/internal/entity/password"
	"ecox/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PasswordRepositoryInterface interface {
	Upsert(p *password.Password) error
	GetByUserID(userID string) (*password.Password, error)
}

type PasswordRepository struct {
	Pool *pgxpool.Pool
	Log  logger.Logger
}

func (r *PasswordRepository) Upsert(p *password.Password) error {
	ctx := context.Background()
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO passwords (id, user_id, hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE
			SET hash = EXCLUDED.hash, updated_at = EXCLUDED.updated_at`,
		p.ID, p.UserID, p.Hash, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("upsert password: %w", err)
	}
	return nil
}

func (r *PasswordRepository) GetByUserID(userID string) (*password.Password, error) {
	ctx := context.Background()
	row := r.Pool.QueryRow(ctx, `
		SELECT id, user_id, hash, created_at, updated_at
		FROM passwords WHERE user_id = $1`, userID)

	var p password.Password
	err := row.Scan(&p.ID, &p.UserID, &p.Hash, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("get password by user_id: %w", err)
	}
	return &p, nil
}
