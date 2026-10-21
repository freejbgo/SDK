package startup_test

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"shield/control/internal/startup"
)

func captureLogOutput(fn func()) string {
	var buf bytes.Buffer
	prev := log.Writer()
	flags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(prev)
		log.SetFlags(flags)
	}()
	fn()
	return buf.String()
}

func TestLogReadyOmitsEnvVarNames(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://shield:db-secret-91@localhost/shield")
	os.Setenv("REDIS_URL", "redis://:redis-secret-91@localhost:6379/0")
	os.Setenv("OPERATOR_PASSWORD", "op-secret-91")

	out := captureLogOutput(func() {
		startup.LogReady("127.0.0.1:8080")
	})

	for _, forbidden := range []string{"DATABASE_URL", "REDIS_URL", "OPERATOR_PASSWORD"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("startup log must not mention %s, got: %q", forbidden, out)
		}
	}
}

func TestLogReadyOmitsSecretValues(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://shield:db-secret-91@localhost/shield")
	os.Setenv("REDIS_URL", "redis://:redis-secret-91@localhost:6379/0")
	os.Setenv("OPERATOR_PASSWORD", "op-secret-91")

	out := captureLogOutput(func() {
		startup.LogReady("127.0.0.1:8080")
	})

	for _, secret := range []string{"db-secret-91", "redis-secret-91", "op-secret-91"} {
		if strings.Contains(out, secret) {
			t.Fatalf("startup log must not contain secret value %q, got: %q", secret, out)
		}
	}
}
