package user

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

type stubRepo struct{ created *User }

func (s *stubRepo) Create(_ context.Context, u *User) error { s.created = u; u.ID = 1; return nil }
func (s *stubRepo) GetByID(context.Context, int64) (*User, error) { return s.created, nil }

func newTestService(r Repository) *Service {
	return NewService(r, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestServiceCreateRejectsEmptyEmail(t *testing.T) {
	_, err := newTestService(&stubRepo{}).Create(context.Background(), CreateUserRequest{Email: ""})
	if err == nil {
		t.Fatal("expected error for empty email")
	}
}

func TestServiceCreatePersists(t *testing.T) {
	repo := &stubRepo{}
	u, err := newTestService(repo).Create(context.Background(), CreateUserRequest{Email: "a@b.c"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if u.ID != 1 || repo.created.Email != "a@b.c" {
		t.Errorf("unexpected user %+v", u)
	}
}
