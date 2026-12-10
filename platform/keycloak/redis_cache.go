package keycloak

import (
	"context"
	"time"

	platformredis "github.com/YIDTech/yuyuid-core/platform/redis"
)

// RedisCache adapts the shared Redis client to the JWKS Cache interface.
type RedisCache struct {
	Client *platformredis.Client
}

func (r RedisCache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	if r.Client == nil {
		return nil, false, nil
	}
	s, ok, err := r.Client.GetString(ctx, key)
	if err != nil || !ok {
		return nil, ok, err
	}
	return []byte(s), true, nil
}

func (r RedisCache) Set(ctx context.Context, key string, val []byte, ttl time.Duration) error {
	if r.Client == nil {
		return nil
	}
	return r.Client.SetString(ctx, key, string(val), ttl)
}
