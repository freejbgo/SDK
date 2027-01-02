package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type operatorInstanceJSON struct {
	ID                string             `json:"id"`
	CustomerLoginName string             `json:"customerLoginName"`
	CustomerEmail     string             `json:"customerEmail"`
	Name              string             `json:"name"`
	Status            string             `json:"status"`
	DisplayStatus     string             `json:"displayStatus"`
	ExpireAt          string             `json:"expireAt"`
	DeviceLimit       int                `json:"deviceLimit"`
	ConcurrencyLimit  int                `json:"concurrencyLimit"`
	BandwidthMbps     int                `json:"bandwidthMbps"`
	NodeGroupID       *string            `json:"nodeGroupId"`
	Rules             []instanceRuleJSON `json:"rules"`
}

func handleGetOperatorInstances(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		ctx := r.Context()
		rows, err := pool.Query(ctx, `
			SELECT i.id, u.login_name, u.email, i.name, i.status, i.expire_at,
				i.device_limit, i.concurrency_limit, i.bandwidth_mbps, i.node_group_id
			FROM instances i
			JOIN users u ON u.id = i.customer_id
			ORDER BY i.created_at ASC, i.id ASC
		`)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		items := make([]operatorInstanceJSON, 0)
		instanceIDs := make([]uuid.UUID, 0)
		for rows.Next() {
			var (
				id               uuid.UUID
				loginName        string
				email            string
				name             string
				status           string
				expireAt         time.Time
				deviceLimit      int
				concurrencyLimit int
				bandwidthMbps    int
				nodeGroupID      *uuid.UUID
			)
			if err := rows.Scan(&id, &loginName, &email, &name, &status, &expireAt, &deviceLimit, &concurrencyLimit, &bandwidthMbps, &nodeGroupID); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			var groupIDJSON *string
			if nodeGroupID != nil {
				s := strings.ToLower(nodeGroupID.String())
				groupIDJSON = &s
			}
			items = append(items, operatorInstanceJSON{
				ID:                id.String(),
				CustomerLoginName: loginName,
				CustomerEmail:     email,
				Name:             name,
				Status:           status,
				DisplayStatus:    effectiveDisplayStatus(status, expireAt),
				ExpireAt:         expireAt.UTC().Format(time.RFC3339Nano),
				DeviceLimit:      deviceLimit,
				ConcurrencyLimit: concurrencyLimit,
				BandwidthMbps:    bandwidthMbps,
				NodeGroupID:      groupIDJSON,
				Rules:            make([]instanceRuleJSON, 0),
			})
			instanceIDs = append(instanceIDs, id)
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		for i, instanceID := range instanceIDs {
			ruleRows, err := pool.Query(ctx, `
				SELECT id, name, local_port, node_port, origin_host, origin_port, created_at
				FROM forward_rules
				WHERE instance_id = $1
				ORDER BY created_at ASC, id ASC
			`, instanceID)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			rules := make([]instanceRuleJSON, 0)
			for ruleRows.Next() {
				var (
					ruleID     uuid.UUID
					ruleName   string
					localPort  int
					nodePort   int
					originHost string
					originPort int
					createdAt  time.Time
				)
				if err := ruleRows.Scan(&ruleID, &ruleName, &localPort, &nodePort, &originHost, &originPort, &createdAt); err != nil {
					ruleRows.Close()
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
				rules = append(rules, instanceRuleJSON{
					ID:         ruleID.String(),
					Name:       ruleName,
					LocalPort:  localPort,
					NodePort:   nodePort,
					OriginHost: originHost,
					OriginPort: originPort,
					CreatedAt:  createdAt.UTC().Format(time.RFC3339Nano),
				})
			}
			ruleRows.Close()
			if err := ruleRows.Err(); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items[i].Rules = rules
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"items": items,
		})
	}
}
