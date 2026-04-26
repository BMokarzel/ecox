package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool creates a connection pool, pings the database, and runs migrations.
func NewPool(dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	if err := migrate(pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return pool, nil
}

func migrate(pool *pgxpool.Pool) error {
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			name              VARCHAR(255) NOT NULL,
			email             VARCHAR(255) NOT NULL UNIQUE,
			role              VARCHAR(50)  NOT NULL DEFAULT 'user',
			permissions       TEXT[]       NOT NULL DEFAULT '{}',
			verification_token UUID        UNIQUE,
			verified_at       TIMESTAMP,
			created_at        TIMESTAMP   NOT NULL DEFAULT NOW(),
			updated_at        TIMESTAMP   NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS passwords (
			id         UUID      PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id    UUID      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			hash       TEXT      NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			UNIQUE(user_id)
		);
	`)
	return err
}
