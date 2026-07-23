package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gendi-org/gendi-example-app/internal/httpx"
	"github.com/gendi-org/gendi-example-app/internal/task"
)

type TaskHandler struct{ svc *task.Service }

func NewTaskHandler(svc *task.Service) *TaskHandler { return &TaskHandler{svc: svc} }

func (h *TaskHandler) Register(mux *http.ServeMux) error {
	mux.HandleFunc("POST /api/v1/users/{userID}/tasks", h.create)
	mux.HandleFunc("GET /api/v1/users/{userID}/tasks", h.list)
	mux.HandleFunc("POST /api/v1/tasks/{taskID}/tags/{tagID}", h.attachTag)
	return nil
}

func (h *TaskHandler) create(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue("userID"), 10, 64)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid userID")
		return
	}
	var req task.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	t, err := h.svc.Create(r.Context(), userID, req)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, t)
}

func (h *TaskHandler) list(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue("userID"), 10, 64)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid userID")
		return
	}
	tasks, err := h.svc.ListByUser(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) attachTag(w http.ResponseWriter, r *http.Request) {
	taskID, err1 := strconv.ParseInt(r.PathValue("taskID"), 10, 64)
	tagID, err2 := strconv.ParseInt(r.PathValue("tagID"), 10, 64)
	if err1 != nil || err2 != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.AttachTag(r.Context(), taskID, tagID); err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "attached"})
}
