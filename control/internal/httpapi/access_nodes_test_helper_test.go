package httpapi_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/netip"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/nodedial"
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
	var nodeID uuid.UUID
	err := pool.QueryRow(ctx, `
		INSERT INTO access_nodes (name, host, region, secret_hash)
		VALUES ($1, $2, 'cn', $3)
		RETURNING id
	`, name, host, secretHash).Scan(&nodeID)
	if err != nil {
		t.Fatalf("insert node: %v", err)
	}

	d4, e4 := dialAddr, egressIP
	var d6, e6 []string
	if dialAddr6 != "" {
		d6 = []string{dialAddr6}
		if egressIP6 != "" {
			e6 = []string{egressIP6}
		} else {
			e6 = []string{egressIP}
		}
	}
	if p, err := netip.ParseAddr(dialAddr); err == nil && p.Is6() {
		if dialAddr6 != "" {
			d4, e4 = dialAddr6, egressIP6
			if e4 == "" {
				e4 = egressIP
			}
			d6 = []string{dialAddr}
			e6 = []string{egressIP}
		} else {
			t.Fatalf("test helper: IPv6-only dial without v4 secondary unsupported")
		}
	}
	parsed, err := nodedial.ParseCreate([]string{d4}, d6, []string{e4}, e6)
	if err != nil {
		t.Fatalf("parse addrs: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer tx.Rollback(ctx)
	if err := nodedial.InsertAddresses(ctx, tx, nodeID, parsed); err != nil {
		t.Fatalf("insert addresses: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

func queryNodeV6Dial(t *testing.T, pool *pgxpool.Pool, ctx context.Context, nodeID string) string {
	var stored string
	err := pool.QueryRow(ctx, `
		SELECT host(addr) FROM node_dial_addresses
		WHERE node_id = $1 AND family(addr) = 6
		ORDER BY sort_order ASC
		LIMIT 1
	`, nodeID).Scan(&stored)
	if err != nil {
		t.Fatalf("v6 dial row: %v", err)
	}
	return stored
}

func queryNodeV6Egress(t *testing.T, pool *pgxpool.Pool, ctx context.Context, nodeID string) string {
	var stored string
	err := pool.QueryRow(ctx, `
		SELECT host(addr) FROM node_egress_addresses
		WHERE node_id = $1 AND family(addr) = 6
		ORDER BY sort_order ASC
		LIMIT 1
	`, nodeID).Scan(&stored)
	if err != nil {
		t.Fatalf("v6 egress row: %v", err)
	}
	return stored
}

func queryNodeV4Dial(t *testing.T, pool *pgxpool.Pool, ctx context.Context, nodeID string) string {
	var stored string
	err := pool.QueryRow(ctx, `
		SELECT host(addr) FROM node_dial_addresses
		WHERE node_id = $1 AND family(addr) = 4
		ORDER BY sort_order ASC
		LIMIT 1
	`, nodeID).Scan(&stored)
	if err != nil {
		t.Fatalf("v4 dial row: %v", err)
	}
	return stored
}