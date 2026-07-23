package task

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, t *Task) error
	ListByUser(ctx context.Context, userID int64) ([]Task, error)
	AttachTag(ctx context.Context, taskID, tagID int64) error
}

type PgRepository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *PgRepository { return &PgRepository{pool: pool} }

func (r *PgRepository) Create(ctx context.Context, t *Task) error {
	if err := r.pool.QueryRow(ctx,
		`INSERT INTO tasks (user_id, title) VALUES ($1, $2) RETURNING id, done, created_at`,
		t.UserID, t.Title,
	).Scan(&t.ID, &t.Done, &t.CreatedAt); err != nil {
		return fmt.Errorf("insert task: %w", err)
	}
	return nil
}

func (r *PgRepository) ListByUser(ctx context.Context, userID int64) ([]Task, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, title, done, created_at FROM tasks WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *PgRepository) AttachTag(ctx context.Context, taskID, tagID int64) error {
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO task_tags (task_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		taskID, tagID,
	); err != nil {
		return fmt.Errorf("attach tag: %w", err)
	}
	return nil
}
