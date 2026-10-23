package httpapi_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func insertTestAccessNode(t *testing.T, pool *pgxpool.Pool, ctx context.Context, name, host, dialAddr, egressIP string) {
	insertTestAccessNodeAddrs(t, pool, ctx, name, host, dialAddr, egressIP, "", "")
}

func insertTestAccessNodeAddrs(t *testing.T, pool *pgxpool.Pool, ctx context.Context, name, host, dialAddr, egressIP, dialAddr6, egressIP6 string) {
	var hashBytes [16]byte
	if _, err := rand.Read(hashBytes[:]); err != nil {
		t.Fatalf("rand: %v", err)
	}
	secretHash := hex.EncodeToString(hashBytes[:])
	var d6, e6 interface{}
	if dialAddr6 != "" {
		d6 = dialAddr6
	}
	if egressIP6 != "" {
		e6 = egressIP6
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO access_nodes (name, host, dial_addr, egress_ip, dial_addr6, egress_ip6, region, secret_hash)
		VALUES ($1, $2, $3, $4, $5, $6, 'cn', $7)
	`, name, host, dialAddr, egressIP, d6, e6, secretHash)
	if err != nil {
		t.Fatalf("insert node: %v", err)
	}
}
