// Package logger provides a thin wrapper around log/slog.
package logger

import (
	"log/slog"
	"os"
)

// New creates a structured JSON logger at the requested level.
// Use level strings: "debug", "info", "warn", "error".
func New(level string) *slog.Logger {
	var l slog.Level
	switch level {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}
