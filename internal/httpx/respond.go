package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gendi-org/gendi-example-app/internal/apperr"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

// WriteServiceError maps a service-layer error to an HTTP status: validation
// (invalid input / violated business rule) → 400, everything else → 500.
func WriteServiceError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, apperr.ErrValidation) {
		status = http.StatusBadRequest
	}
	WriteError(w, status, err.Error())
}
