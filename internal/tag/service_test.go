package tag

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/gendi-org/gendi-example-app/internal/apperr"
)

type stubRepo struct{ created *Tag }

func (s *stubRepo) Create(_ context.Context, tg *Tag) error      { s.created = tg; tg.ID = 1; return nil }
func (s *stubRepo) GetByID(context.Context, int64) (*Tag, error) { return s.created, nil }

func TestServiceCreateRejectsEmptyName(t *testing.T) {
	svc := NewService(&stubRepo{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := svc.Create(context.Background(), CreateTagRequest{Name: ""}); !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected apperr.ErrValidation, got %v", err)
	}
}
