package task

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/gendi-org/gendi-example-app/internal/apperr"
	"github.com/gendi-org/gendi-example-app/internal/tag"
	"github.com/gendi-org/gendi-example-app/internal/user"
)

type UserGetter interface {
	Get(ctx context.Context, id int64) (*user.User, error)
}

type TagGetter interface {
	Get(ctx context.Context, id int64) (*tag.Tag, error)
}

type Service struct {
	repo  Repository
	users UserGetter
	tags  TagGetter
	log   *slog.Logger
}

func NewService(repo Repository, users UserGetter, tags TagGetter, log *slog.Logger) *Service {
	return &Service{repo: repo, users: users, tags: tags, log: log}
}

func (s *Service) Create(ctx context.Context, userID int64, req CreateTaskRequest) (*Task, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: title is required", apperr.ErrValidation)
	}
	if _, err := s.users.Get(ctx, userID); err != nil {
		return nil, fmt.Errorf("%w: unknown user %d: %v", apperr.ErrValidation, userID, err)
	}
	t := &Task{UserID: userID, Title: title}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	s.log.Info("task created", "id", t.ID, "user_id", userID)
	return t, nil
}

func (s *Service) ListByUser(ctx context.Context, userID int64) ([]Task, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *Service) AttachTag(ctx context.Context, taskID, tagID int64) error {
	if _, err := s.tags.Get(ctx, tagID); err != nil {
		return fmt.Errorf("%w: unknown tag %d: %v", apperr.ErrValidation, tagID, err)
	}
	return s.repo.AttachTag(ctx, taskID, tagID)
}
