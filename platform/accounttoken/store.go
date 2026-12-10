// Package accounttoken issues single-use tokens for account e-mails (verify e-mail, reset password).
//
// A token is 32 random bytes (base64url). Redis only ever sees its SHA-256:
//
//	auth:acct:<purpose>:<sha256hex>        -> userID      (TTL)
//	auth:acct:<purpose>:user:<userID>      -> sha256hex   (TTL) newest token per user and purpose
package accounttoken

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

type Purpose string

const (
	PurposeVerify Purpose = "verify"
	PurposeReset  Purpose = "reset"
)

var ErrInvalid = errors.New("accounttoken: invalid token")

type KV interface {
	GetString(ctx context.Context, key string) (string, bool, error)
	SetString(ctx context.Context, key, val string, ttl time.Duration) error
	GetDel(ctx context.Context, key string) (string, bool, error)
	TTL(ctx context.Context, key string) (time.Duration, error)
	Delete(ctx context.Context, keys ...string) error
}

type Store struct {
	kv  KV
	now func() time.Time
}

func New(kv KV) *Store { return &Store{kv: kv, now: time.Now} }

func hashOf(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func tokenKey(p Purpose, hash string) string  { return "auth:acct:" + string(p) + ":" + hash }
func userKey(p Purpose, userID string) string { return "auth:acct:" + string(p) + ":user:" + userID }

func (s *Store) Issue(ctx context.Context, p Purpose, userID string, ttl time.Duration) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	hash := hashOf(raw)

	if prev, ok, err := s.kv.GetString(ctx, userKey(p, userID)); err != nil {
		return "", err
	} else if ok && prev != "" {
		if err := s.kv.Delete(ctx, tokenKey(p, prev)); err != nil {
			return "", err
		}
	}
	if err := s.kv.SetString(ctx, tokenKey(p, hash), userID, ttl); err != nil {
		return "", err
	}
	if err := s.kv.SetString(ctx, userKey(p, userID), hash, ttl); err != nil {
		return "", err
	}
	return raw, nil
}

type Consumed struct {
	UserID   string
	purpose  Purpose
	hash     string
	deadline time.Time
}

func (s *Store) Consume(ctx context.Context, p Purpose, raw string) (*Consumed, error) {
	if len(raw) != 43 {
		return nil, ErrInvalid
	}
	if _, err := base64.RawURLEncoding.DecodeString(raw); err != nil {
		return nil, ErrInvalid
	}
	hash := hashOf(raw)
	key := tokenKey(p, hash)
	ttl, err := s.kv.TTL(ctx, key)
	if err != nil {
		return nil, err
	}
	userID, ok, err := s.kv.GetDel(ctx, key)
	if err != nil {
		return nil, err
	}
	if !ok || userID == "" {
		return nil, ErrInvalid
	}
	return &Consumed{UserID: userID, purpose: p, hash: hash, deadline: s.now().Add(ttl)}, nil
}

func (s *Store) Restore(ctx context.Context, c *Consumed) error {
	if c == nil {
		return nil
	}
	remaining := c.deadline.Sub(s.now())
	if remaining <= 0 {
		return nil
	}
	current, ok, err := s.kv.GetString(ctx, userKey(c.purpose, c.UserID))
	if err != nil {
		return err
	}
	if ok && current != c.hash {
		return nil
	}
	return s.kv.SetString(ctx, tokenKey(c.purpose, c.hash), c.UserID, remaining)
}

func (s *Store) Finish(ctx context.Context, c *Consumed) error {
	if c == nil {
		return nil
	}
	current, ok, err := s.kv.GetString(ctx, userKey(c.purpose, c.UserID))
	if err != nil || !ok || current != c.hash {
		return err
	}
	return s.kv.Delete(ctx, userKey(c.purpose, c.UserID))
}
