package handler

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gendi-org/gendi-example-app/internal/httpx"
)

type HealthzHandler struct {
	pool *pgxpool.Pool
}

func NewHealthzHandler(pool *pgxpool.Pool) *HealthzHandler {
	return &HealthzHandler{pool: pool}
}

func (h *HealthzHandler) Register(mux *http.ServeMux) error {
	mux.HandleFunc("GET /healthz", h.check)
	return nil
}

func (h *HealthzHandler) check(w http.ResponseWriter, r *http.Request) {
	if err := h.pool.Ping(r.Context()); err != nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "db down")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
