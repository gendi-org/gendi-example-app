package slogx

import (
	"log/slog"
)

// LogLevel adapts slog.Level to go-flags' Unmarshaler interface.
//
// slog.Level implements encoding.TextUnmarshaler, whereas go-flags expects
// UnmarshalFlag. Delegating to UnmarshalText preserves slog's accepted names
// (DEBUG, INFO, WARN, ERROR) and its validation.
type LogLevel slog.Level

func (l *LogLevel) UnmarshalFlag(value string) error {
	var level slog.Level
	if err := level.UnmarshalText([]byte(value)); err != nil {
		return err
	}
	*l = LogLevel(level)
	return nil
}
