package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func PostgreSQL(ctx context.Context, connection string) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, connection)
}
