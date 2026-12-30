package nodedial

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// InsertAddresses writes dial and egress rows for a new node (call inside a transaction).
func InsertAddresses(ctx context.Context, tx pgx.Tx, nodeID uuid.UUID, p ParsedAddressLists) error {
	order := 0
	for i, a := range p.DialV4 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO node_dial_addresses (node_id, addr, sort_order) VALUES ($1, $2::inet, $3)
		`, nodeID, a, order); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO node_egress_addresses (node_id, addr, sort_order) VALUES ($1, $2::inet, $3)
		`, nodeID, p.EgressV4[i], order); err != nil {
			return err
		}
		order++
	}
	for i, a := range p.DialV6 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO node_dial_addresses (node_id, addr, sort_order) VALUES ($1, $2::inet, $3)
		`, nodeID, a, order); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO node_egress_addresses (node_id, addr, sort_order) VALUES ($1, $2::inet, $3)
		`, nodeID, p.EgressV6[i], order); err != nil {
			return err
		}
		order++
	}
	return nil
}

// DialAddrsByNodeID returns ordered dial address strings per node.
func DialAddrsByNodeID(ctx context.Context, pool interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, nodeIDs []uuid.UUID) (map[uuid.UUID][]string, error) {
	out := map[uuid.UUID][]string{}
	if len(nodeIDs) == 0 {
		return out, nil
	}
	rows, err := pool.Query(ctx, `
		SELECT node_id, host(addr)
		FROM node_dial_addresses
		WHERE node_id = ANY($1)
		ORDER BY node_id, sort_order ASC
	`, nodeIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var host string
		if err := rows.Scan(&id, &host); err != nil {
			return nil, err
		}
		out[id] = append(out[id], host)
	}
	return out, rows.Err()
}

// AddressesForNodes loads dial and egress strings ordered by sort_order for each node.
func AddressesForNodes(ctx context.Context, pool interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, nodeIDs []uuid.UUID) (dials map[uuid.UUID][]string, egress map[uuid.UUID][]string, err error) {
	dials = map[uuid.UUID][]string{}
	egress = map[uuid.UUID][]string{}
	if len(nodeIDs) == 0 {
		return dials, egress, nil
	}
	rows, err := pool.Query(ctx, `
		SELECT node_id, host(addr)
		FROM node_dial_addresses
		WHERE node_id = ANY($1)
		ORDER BY node_id, sort_order ASC
	`, nodeIDs)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var host string
		if err := rows.Scan(&id, &host); err != nil {
			return nil, nil, err
		}
		dials[id] = append(dials[id], host)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	rows, err = pool.Query(ctx, `
		SELECT node_id, host(addr)
		FROM node_egress_addresses
		WHERE node_id = ANY($1)
		ORDER BY node_id, sort_order ASC
	`, nodeIDs)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var host string
		if err := rows.Scan(&id, &host); err != nil {
			return nil, nil, err
		}
		egress[id] = append(egress[id], host)
	}
	return dials, egress, rows.Err()
}

// ReplaceAddresses deletes existing dial/egress rows for a node and writes new ones (inside a transaction).
func ReplaceAddresses(ctx context.Context, tx pgx.Tx, nodeID uuid.UUID, p ParsedAddressLists) error {
	if _, err := tx.Exec(ctx, `DELETE FROM node_egress_addresses WHERE node_id = $1`, nodeID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM node_dial_addresses WHERE node_id = $1`, nodeID); err != nil {
		return err
	}
	return InsertAddresses(ctx, tx, nodeID, p)
}