package utils

import (
	"log/slog"
	"strings"
)

func ParseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func BoolOr(p *bool, def bool) bool {
	if p != nil {
		return *p
	}
	return def
}

func IntOr(p *int, def int) int {
	if p != nil {
		return *p
	}
	return def
}
