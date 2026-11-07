// Package session issues and validates console bearer tokens (Redis-backed).
package session

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrNotFound = errors.New("session not found")

const ConsoleTTL = 12 * time.Hour

type ConsoleSession struct {
	UserID string
	Role   string
}

func Save(ctx context.Context, rdb *redis.Client, userID, role, token string) error {
	payload, err := json.Marshal(map[string]string{
		"userId": userID,
		"role":   role,
	})
	if err != nil {
		return err
	}
	key := "console:" + token
	pipe := rdb.TxPipeline()
	pipe.Set(ctx, key, payload, ConsoleTTL)
	pipe.SAdd(ctx, "user-tokens:"+userID, token)
	_, err = pipe.Exec(ctx)
	return err
}

func Get(ctx context.Context, rdb *redis.Client, token string) (ConsoleSession, error) {
	raw, err := rdb.Get(ctx, "console:"+token).Result()
	if err == redis.Nil {
		return ConsoleSession{}, ErrNotFound
	}
	if err != nil {
		return ConsoleSession{}, err
	}
	var parsed struct {
		UserID string `json:"userId"`
		Role   string `json:"role"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return ConsoleSession{}, err
	}
	return ConsoleSession{UserID: parsed.UserID, Role: parsed.Role}, nil
}

func BearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	return strings.TrimSpace(header[len(prefix):]), true
}

func Delete(ctx context.Context, rdb *redis.Client, token string) error {
	sess, err := Get(ctx, rdb, token)
	if err != nil {
		return err
	}
	pipe := rdb.TxPipeline()
	pipe.Del(ctx, "console:"+token)
	pipe.SRem(ctx, "user-tokens:"+sess.UserID, token)
	_, err = pipe.Exec(ctx)
	return err
}

func RevokeAll(ctx context.Context, rdb *redis.Client, userID string) error {
	setKey := "user-tokens:" + userID
	tokens, err := rdb.SMembers(ctx, setKey).Result()
	if err != nil {
		return err
	}
	pipe := rdb.TxPipeline()
	for _, token := range tokens {
		pipe.Del(ctx, "console:"+token)
	}
	pipe.Del(ctx, setKey)
	_, err = pipe.Exec(ctx)
	return err
}
