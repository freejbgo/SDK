package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	nodeOfflineAfter   = 5 * time.Minute
	instanceExpireWarn = 7 * 24 * time.Hour
)

type operatorAlertJSON struct {
	Kind        string `json:"kind"`
	Severity    string `json:"severity"`
	Summary     string `json:"summary"`
	NodeID      string `json:"nodeId,omitempty"`
	NodeName    string `json:"nodeName,omitempty"`
	InstanceID  string `json:"instanceId,omitempty"`
	InstanceName string `json:"instanceName,omitempty"`
	CustomerEmail string `json:"customerEmail,omitempty"`
	OccurredAt  string `json:"occurredAt"`
}

func handleGetOperatorAlerts(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		ctx := r.Context()
		now := time.Now().UTC()
		staleBefore := now.Add(-nodeOfflineAfter)
		expireBefore := now.Add(instanceExpireWarn)

		var items []operatorAlertJSON

		nodeRows, err := pool.Query(ctx, `
			SELECT id, name, COALESCE(last_heartbeat_at, 'epoch'::timestamptz)
			FROM access_nodes
			WHERE trusted = true
			  AND (last_heartbeat_at IS NULL OR last_heartbeat_at < $1)
			ORDER BY name ASC
		`, staleBefore)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		for nodeRows.Next() {
			var id uuid.UUID
			var name string
			var hb time.Time
			if err := nodeRows.Scan(&id, &name, &hb); err != nil {
				nodeRows.Close()
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			at := hb
			if hb.IsZero() || hb.Year() < 1971 {
				at = now
			}
			items = append(items, operatorAlertJSON{
				Kind:       "node.offline",
				Severity:   "warning",
				Summary:    name,
				NodeID:     id.String(),
				NodeName:   name,
				OccurredAt: at.UTC().Format(time.RFC3339Nano),
			})
		}
		nodeRows.Close()
		if err := nodeRows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		instRows, err := pool.Query(ctx, `
			SELECT i.id, i.name, u.email, i.expire_at
			FROM instances i
			JOIN users u ON u.id = i.customer_id
			WHERE i.status = 'active'
			  AND i.expire_at > now()
			  AND i.expire_at <= $1
			ORDER BY i.expire_at ASC
		`, expireBefore)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		for instRows.Next() {
			var id uuid.UUID
			var name, email string
			var expireAt time.Time
			if err := instRows.Scan(&id, &name, &email, &expireAt); err != nil {
				instRows.Close()
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items = append(items, operatorAlertJSON{
				Kind:          "instance.expiring",
				Severity:      "info",
				Summary:       name,
				InstanceID:    id.String(),
				InstanceName:  name,
				CustomerEmail: email,
				OccurredAt:    expireAt.UTC().Format(time.RFC3339Nano),
			})
		}
		instRows.Close()
		if err := instRows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if items == nil {
			items = []operatorAlertJSON{}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": items,
			"thresholds": map[string]string{
				"nodeOfflineAfter":   nodeOfflineAfter.String(),
				"instanceExpireWarn": instanceExpireWarn.String(),
			},
		})
	}
}