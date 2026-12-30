// Package bootstrap provisions the default operator on control startup.
package bootstrap

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/auth"
)

const argon2Prefix = "$argon2id$v=19$m=65536,t=2,p=2$"

var operatorHashParams = argon2id.Params{
	Memory:      64 * 1024,
	Iterations:  2,
	Parallelism: 2,
	SaltLength:  16,
	KeyLength:   32,
}

// EnsureOperator creates the first operator when users is empty and env is set.
func EnsureOperator(ctx context.Context, pool *pgxpool.Pool) error {
	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	emailRaw := os.Getenv("OPERATOR_EMAIL")
	password := os.Getenv("OPERATOR_PASSWORD")
	if emailRaw == "" || password == "" {
		return fmt.Errorf("OPERATOR_EMAIL and OPERATOR_PASSWORD are required when users is empty")
	}

	email, err := auth.NormalizeEmail(emailRaw)
	if err != nil {
		return err
	}

	loginNameRaw := strings.TrimSpace(os.Getenv("OPERATOR_LOGIN_NAME"))
	if loginNameRaw == "" {
		loginNameRaw = "admin"
	}
	loginName, err := auth.NormalizeLoginName(loginNameRaw)
	if err != nil {
		return fmt.Errorf("invalid OPERATOR_LOGIN_NAME")
	}
	pwLen := len(password)
	if pwLen < 8 || pwLen > 72 {
		return fmt.Errorf("invalid operator password length")
	}

	hash, err := argon2id.CreateHash(password, &operatorHashParams)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(hash, argon2Prefix) {
		return fmt.Errorf("unexpected password hash format")
	}

	_, err = pool.Exec(ctx,
		"INSERT INTO users (login_name, email, password_hash, role) VALUES ($1, $2, $3, 'operator')",
		loginName, email, hash,
	)
	return err
}
