package tag

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/gendi-org/gendi-example-app/internal/apperr"
)

type Service struct {
	repo Repository
	log  *slog.Logger
}

func NewService(repo Repository, log *slog.Logger) *Service {
	return &Service{repo: repo, log: log}
}

func (s *Service) Create(ctx context.Context, req CreateTagRequest) (*Tag, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", apperr.ErrValidation)
	}
	t := &Tag{Name: name}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	s.log.Info("tag created", "id", t.ID)
	return t, nil
}

func (s *Service) Get(ctx context.Context, id int64) (*Tag, error) {
	return s.repo.GetByID(ctx, id)
}
