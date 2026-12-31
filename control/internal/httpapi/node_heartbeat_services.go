package httpapi

import (
	"context"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/ca"
)

// loadHeartbeatServices returns forward rules this node should align in gost — same
// instance↔node eligibility as session bootstrap (shared pool vs dedicated groups).

type heartbeatServiceJSON struct {
	Name         string `json:"name"`
	ListenPort   int    `json:"listenPort"`
	OriginHost   string `json:"originHost"`
	OriginPort   int    `json:"originPort"`
	InstanceID   string `json:"instanceId"`
	ClientCaPem  string `json:"clientCaPem"`
}

func loadHeartbeatServices(ctx context.Context, pool *pgxpool.Pool, nodeID uuid.UUID) ([]heartbeatServiceJSON, error) {
	caBase, err := ca.Dir()
	if err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx, `
		SELECT fr.id, fr.node_port, fr.origin_host, fr.origin_port, fr.instance_id
		FROM forward_rules fr
		INNER JOIN instances i ON i.id = fr.instance_id
		INNER JOIN access_nodes n ON n.id = $1
		INNER JOIN node_groups ng ON ng.id = n.node_group_id
		WHERE i.status = 'active' AND i.expire_at > now()
		  AND (
		    (i.node_group_id IS NULL AND ng.shared = true)
		    OR (
		      i.node_group_id IS NOT NULL
		      AND (ng.shared = true OR i.node_group_id = n.node_group_id)
		    )
		  )
		ORDER BY fr.created_at ASC, fr.id ASC`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	certCache := make(map[string]string)
	services := make([]heartbeatServiceJSON, 0)
	for rows.Next() {
		var (
			ruleID     uuid.UUID
			nodePort   int
			originHost string
			originPort int
			instanceID uuid.UUID
		)
		if err := rows.Scan(&ruleID, &nodePort, &originHost, &originPort, &instanceID); err != nil {
			return nil, err
		}
		instKey := ca.InstanceIDString(instanceID)
		pem, ok := certCache[instKey]
		if !ok {
			raw, err := os.ReadFile(ca.InstanceCertPath(caBase, instKey))
			if err != nil {
				return nil, err
			}
			pem = string(raw)
			certCache[instKey] = pem
		}
		services = append(services, heartbeatServiceJSON{
			Name:        "rule-" + strings.ToLower(ruleID.String()),
			ListenPort:  nodePort,
			OriginHost:  originHost,
			OriginPort:  originPort,
			InstanceID:  instKey,
			ClientCaPem: pem,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return services, nil
}
