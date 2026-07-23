package testutils

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gendi-org/gendi-example-app/migrations"
)

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	return migrations.Up(ctx, pool)
}
