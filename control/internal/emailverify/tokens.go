package emailverify

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const tokenTTL = 24 * time.Hour

var ErrNotFound = errors.New("verify token not found")

func Create(ctx context.Context, rdb *redis.Client, userID string) (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf[:])
	key := "emailverify:" + token
	if err := rdb.Set(ctx, key, userID, tokenTTL).Err(); err != nil {
		return "", err
	}
	return token, nil
}

func Revoke(ctx context.Context, rdb *redis.Client, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	return rdb.Del(ctx, "emailverify:"+token).Err()
}

func Consume(ctx context.Context, rdb *redis.Client, token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", ErrNotFound
	}
	key := "emailverify:" + token
	userID, err := rdb.GetDel(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrNotFound
		}
		return "", err
	}
	if userID == "" {
		return "", ErrNotFound
	}
	return userID, nil
}

func VerifyLink(consolePublicURL, token string) string {
	base := strings.TrimSpace(consolePublicURL)
	if base == "" {
		return ""
	}
	base = strings.TrimRight(base, "/")
	return fmt.Sprintf("%s/verify-email?token=%s", base, token)
}