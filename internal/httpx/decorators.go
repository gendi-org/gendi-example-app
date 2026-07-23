package httpx

import (
	"log/slog"
	"net/http"
	"time"
)

// VersionHeaderDecorator stamps every response with the app version.
func VersionHeaderDecorator(inner http.Handler, version string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-App-Version", version)
		inner.ServeHTTP(w, r)
	})
}

type LoggingDecorator struct{ log *slog.Logger }

func NewLoggingDecorator(log *slog.Logger) *LoggingDecorator { return &LoggingDecorator{log: log} }

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (d *LoggingDecorator) Decorate(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		inner.ServeHTTP(rec, r)
		d.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).String(),
		)
	})
}
