package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVersionHeaderDecorator(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	h := VersionHeaderDecorator(inner, "v1.2.3")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	if got := rec.Header().Get("X-App-Version"); got != "v1.2.3" {
		t.Errorf("X-App-Version = %q, want v1.2.3", got)
	}
}
