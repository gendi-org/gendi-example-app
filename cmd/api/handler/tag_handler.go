package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gendi-org/gendi-example-app/internal/httpx"
	"github.com/gendi-org/gendi-example-app/internal/tag"
)

type TagHandler struct {
	svc *tag.Service
}

func NewTagHandler(svc *tag.Service) *TagHandler {
	return &TagHandler{svc: svc}
}

func (h *TagHandler) Register(mux *http.ServeMux) error {
	mux.HandleFunc("POST /api/v1/tags", h.create)
	return nil
}

func (h *TagHandler) create(w http.ResponseWriter, r *http.Request) {
	var req tag.CreateTagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	t, err := h.svc.Create(r.Context(), req)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, t)
}
