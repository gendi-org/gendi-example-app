package slogx

import (
	"log/slog"
	"testing"
)

func TestLogLevelUnmarshalFlag(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  slog.Level
	}{
		{name: "debug", value: "DEBUG", want: slog.LevelDebug},
		{name: "info", value: "INFO", want: slog.LevelInfo},
		{name: "warn", value: "WARN", want: slog.LevelWarn},
		{name: "error", value: "ERROR", want: slog.LevelError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var level LogLevel
			if err := level.UnmarshalFlag(tt.value); err != nil {
				t.Fatalf("UnmarshalFlag(%q): %v", tt.value, err)
			}
			if got := slog.Level(level); got != tt.want {
				t.Errorf("level = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestLogLevelUnmarshalFlagInvalidValueDoesNotChangeLevel(t *testing.T) {
	level := LogLevel(slog.LevelWarn)

	if err := level.UnmarshalFlag("verbose"); err == nil {
		t.Fatal("UnmarshalFlag(\"verbose\") returned nil error")
	}
	if got := slog.Level(level); got != slog.LevelWarn {
		t.Errorf("level = %s, want %s", got, slog.LevelWarn)
	}
}
