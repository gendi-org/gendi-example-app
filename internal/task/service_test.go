package task

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"github.com/gendi-org/gendi-example-app/internal/apperr"
	"github.com/gendi-org/gendi-example-app/internal/tag"
	"github.com/gendi-org/gendi-example-app/internal/user"
)

type stubRepo struct{ created *Task }

func (s *stubRepo) Create(_ context.Context, t *Task) error           { s.created = t; t.ID = 7; return nil }
func (s *stubRepo) ListByUser(context.Context, int64) ([]Task, error) { return nil, nil }
func (s *stubRepo) AttachTag(context.Context, int64, int64) error     { return nil }

type stubUsers struct{ exists bool }

func (s stubUsers) Get(_ context.Context, id int64) (*user.User, error) {
	if !s.exists {
		return nil, fmt.Errorf("not found")
	}
	return &user.User{ID: id}, nil
}

type stubTags struct{}

func (stubTags) Get(_ context.Context, id int64) (*tag.Tag, error) { return &tag.Tag{ID: id}, nil }

func newSvc(exists bool, r Repository) *Service {
	return NewService(r, stubUsers{exists: exists}, stubTags{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestCreateRejectsUnknownUser(t *testing.T) {
	if _, err := newSvc(false, &stubRepo{}).Create(context.Background(), 99, CreateTaskRequest{Title: "x"}); !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected apperr.ErrValidation when user missing, got %v", err)
	}
}

func TestCreatePersistsForKnownUser(t *testing.T) {
	repo := &stubRepo{}
	tk, err := newSvc(true, repo).Create(context.Background(), 1, CreateTaskRequest{Title: "x"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if tk.ID != 7 || tk.UserID != 1 {
		t.Errorf("unexpected task %+v", tk)
	}
}
