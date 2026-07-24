package httpx

import (
	"log/slog"
	"net/http"

	"github.com/felixge/httpsnoop"
)

type LoggingDecorator struct {
	log *slog.Logger
}

func NewLoggingDecorator(log *slog.Logger) *LoggingDecorator {
	return &LoggingDecorator{log: log}
}

func (d *LoggingDecorator) getLevelByCode(code int) slog.Level {
	if code < 400 {
		return slog.LevelDebug
	}

	if code < 500 {
		return slog.LevelWarn
	}

	return slog.LevelError
}

func (d *LoggingDecorator) Decorate(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metrics := httpsnoop.CaptureMetrics(inner, w, r)

		d.log.Log(r.Context(), d.getLevelByCode(metrics.Code), "http request",
			slog.String("method", r.Method),
			slog.String("url", r.URL.Path),
			slog.Int("status", metrics.Code),
			slog.Duration("duration", metrics.Duration),
			slog.Int64("written", metrics.Written),
		)
	})
}
