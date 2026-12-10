package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

func RequestLogger(log *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		log.Info(
			"request",
			"method", c.Method(),
			"url", c.OriginalURL(),
			"ip", c.IP(),
			"latency", time.Since(start),
			"status", c.Response().StatusCode(),
			"path", c.Path(),
			"bytes", len(c.Response().Body()),
			"requestId", c.Locals("requestId"),
		)
		return err
	}
}
