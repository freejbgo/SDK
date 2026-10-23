package httpapi_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func insertTestAccessNode(t *testing.T, pool *pgxpool.Pool, ctx context.Context, name, host, dialAddr, egressIP string) {
	var hashBytes [16]byte
	if _, err := rand.Read(hashBytes[:]); err != nil {
		t.Fatalf("rand: %v", err)
	}
	secretHash := hex.EncodeToString(hashBytes[:])
	_, err := pool.Exec(ctx, `
		INSERT INTO access_nodes (name, host, dial_addr, egress_ip, region, secret_hash)
		VALUES ($1, $2, $3, $4, 'cn', $5)
	`, name, host, dialAddr, egressIP, secretHash)
	if err != nil {
		t.Fatalf("insert node: %v", err)
	}
}
