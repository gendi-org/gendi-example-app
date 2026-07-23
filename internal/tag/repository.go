package tag

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gendi-org/gendi-example-app/internal/apperr"
)

type Repository interface {
	Create(ctx context.Context, t *Tag) error
	GetByID(ctx context.Context, id int64) (*Tag, error)
}

type PgRepository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *PgRepository { return &PgRepository{pool: pool} }

func (r *PgRepository) Create(ctx context.Context, t *Tag) error {
	if err := r.pool.QueryRow(ctx,
		`INSERT INTO tags (name) VALUES ($1) RETURNING id`, t.Name,
	).Scan(&t.ID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: tag name already exists", apperr.ErrValidation)
		}
		return fmt.Errorf("insert tag: %w", err)
	}
	return nil
}

func (r *PgRepository) GetByID(ctx context.Context, id int64) (*Tag, error) {
	t := &Tag{}
	if err := r.pool.QueryRow(ctx,
		`SELECT id, name FROM tags WHERE id = $1`, id,
	).Scan(&t.ID, &t.Name); err != nil {
		return nil, fmt.Errorf("get tag %d: %w", id, err)
	}
	return t, nil
}
