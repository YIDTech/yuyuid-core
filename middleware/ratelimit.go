package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/YIDTech/yuyuid-core/utils/response"
)

// RateCounter is the Redis subset AccountRateLimit needs.
type RateCounter interface {
	AllowRate(ctx context.Context, key string, limit int, window time.Duration) (bool, int64, error)
}

type AccountLimit struct {
	Action   string
	PerIP    int
	PerEmail int // 0 = no per-e-mail limit
	Window   time.Duration
}

// AccountRateLimit protects public account flows. It fails CLOSED (503) when
// Redis is unavailable so email-sending endpoints cannot be abused.
func AccountRateLimit(rdb RateCounter, l AccountLimit) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if rdb == nil {
			return response.ServiceUnavailable("auth.account.unavailable")
		}
		ctx := c.UserContext()
		keys := []struct {
			key   string
			limit int
		}{{fmt.Sprintf("auth:rl:%s:ip:%s", l.Action, c.IP()), l.PerIP}}

		if l.PerEmail > 0 {
			var body struct {
				Email string `json:"email"`
			}
			if json.Unmarshal(c.Body(), &body) == nil {
				if email := strings.ToLower(strings.TrimSpace(body.Email)); email != "" {
					sum := sha256.Sum256([]byte(email))
					keys = append(keys, struct {
						key   string
						limit int
					}{fmt.Sprintf("auth:rl:%s:email:%s", l.Action, hex.EncodeToString(sum[:8])), l.PerEmail})
				}
			}
		}

		for _, k := range keys {
			allowed, _, err := rdb.AllowRate(ctx, k.key, k.limit, l.Window)
			if err != nil {
				return response.ServiceUnavailable("auth.account.unavailable")
			}
			if !allowed {
				c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int(l.Window.Seconds())))
				return response.TooManyRequests("general.rate_limit.exceeded")
			}
		}
		return c.Next()
	}
}
