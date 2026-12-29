package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type operatorAuditEventJSON struct {
	ID          string          `json:"id"`
	ActorUserID string          `json:"actorUserId"`
	Action      string          `json:"action"`
	TargetType  string          `json:"targetType"`
	TargetID    string          `json:"targetId"`
	Detail      json.RawMessage `json:"detail"`
	CreatedAt   string          `json:"createdAt"`
}

func writeOperatorAudit(ctx context.Context, pool *pgxpool.Pool, actorUserID, action, targetType, targetID string, detail any) {
	actor, err := uuid.Parse(actorUserID)
	if err != nil {
		return
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		raw = []byte("{}")
	}
	_, _ = pool.Exec(ctx, `
		INSERT INTO operator_audit_events (actor_user_id, action, target_type, target_id, detail)
		VALUES ($1, $2, $3, $4, $5::jsonb)
	`, actor, action, targetType, targetID, raw)
}

func handleGetOperatorAudit(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		limit := 100
		if q := r.URL.Query().Get("limit"); q != "" {
			if n, err := strconv.Atoi(q); err == nil && n > 0 {
				limit = n
			}
		}
		if limit > 500 {
			limit = 500
		}

		ctx := r.Context()
		rows, err := pool.Query(ctx, `
			SELECT id, actor_user_id, action, target_type, target_id, detail, created_at
			FROM operator_audit_events
			ORDER BY created_at DESC, id DESC
			LIMIT $1
		`, limit)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		var items []operatorAuditEventJSON
		for rows.Next() {
			var (
				id, actorID           uuid.UUID
				action, targetType, tid string
				detail                []byte
				created               time.Time
			)
			if err := rows.Scan(&id, &actorID, &action, &targetType, &tid, &detail, &created); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items = append(items, operatorAuditEventJSON{
				ID:          id.String(),
				ActorUserID: actorID.String(),
				Action:      action,
				TargetType:  targetType,
				TargetID:    tid,
				Detail:      json.RawMessage(detail),
				CreatedAt:   created.UTC().Format(time.RFC3339Nano),
			})
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if items == nil {
			items = []operatorAuditEventJSON{}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
	}
}