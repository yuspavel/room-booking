package repository

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const PG_DSN = "postgres://user:Qwerty123@localhost:5430/roombook?sslmode=disable"

type pgxRepository struct {
	db *pgxpool.Pool
}

func NewPgxRepository(db *pgxpool.Pool) *pgxRepository {
	return &pgxRepository{db: db}
}

func newTestPgxRepository(t *testing.T) (*pgxRepository, error) {
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(PG_DSN)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	t.Cleanup(func() {
		fmt.Printf("repository.newTestPgxPool: %s", "Closing pool")
		defer pool.Close()
	})
	return &pgxRepository{db: pool}, nil
}
