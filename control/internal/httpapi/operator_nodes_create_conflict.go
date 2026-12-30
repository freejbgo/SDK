package httpapi

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func nodeCreateConflictCode(ctx context.Context, pool *pgxpool.Pool, name, host string, dialAddrs []string) (string, error) {
	var one int
	err := pool.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE name = $1 LIMIT 1`, name).Scan(&one)
	if err == nil {
		return "name_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	err = pool.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE host = $1 LIMIT 1`, host).Scan(&one)
	if err == nil {
		return "host_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	if len(dialAddrs) == 0 {
		return "", nil
	}
	err = pool.QueryRow(ctx, `
		SELECT 1 FROM node_dial_addresses WHERE addr = ANY($1::inet[]) LIMIT 1
	`, dialAddrs).Scan(&one)
	if err == nil {
		return "dial_addr_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return "", nil
}

func nodeUpdateConflictCode(ctx context.Context, pool *pgxpool.Pool, nodeID uuid.UUID, name string, dialAddrs []string) (string, error) {
	var one int
	err := pool.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE name = $1 AND id <> $2 LIMIT 1`, name, nodeID).Scan(&one)
	if err == nil {
		return "name_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	if len(dialAddrs) == 0 {
		return "", nil
	}
	err = pool.QueryRow(ctx, `
		SELECT 1 FROM node_dial_addresses WHERE addr = ANY($1::inet[]) AND node_id <> $2 LIMIT 1
	`, dialAddrs, nodeID).Scan(&one)
	if err == nil {
		return "dial_addr_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return "", nil
}