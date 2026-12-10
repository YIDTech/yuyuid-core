package logger

import (
	"log/slog"
	"os"
	"strings"

	"github.com/YIDTech/yuyuid-core/utils"
)

func New(env, level string) *slog.Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: utils.ParseLevel(level)}

	if strings.EqualFold(env, "production") {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}
