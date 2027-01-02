package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/instancekey"
)

func handlePostOperatorCustomerInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		customerID, ok := parsePathUUID(w, r, "customerId")
		if !ok {
			return
		}
		var body struct {
			Name string `json:"name"`
		}
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		name, valid := normalizeInstanceName(body.Name)
		if !valid {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		ctx := r.Context()
		var role string
		err := pool.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, customerID).Scan(&role)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if role != "customer" {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		out, err := insertInstanceForCustomer(ctx, pool, customerID, name)
		if err != nil {
			if errors.Is(err, errInstanceCapReached) {
				writeJSONError(w, http.StatusForbidden, "instance_cap_reached", "instance cap reached")
				return
			}
			if errors.Is(err, errInstanceNameTaken) {
				writeJSONError(w, http.StatusConflict, "name_taken", "name taken")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		writeOperatorAudit(ctx, pool, sess.UserID, "instance.create", "instance", out.ID, map[string]string{"customerId": customerID.String()})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(out)
	}
}

func handleDeleteOperatorInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		instanceID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}
		okDel, err := deleteInstanceRecord(r.Context(), pool, instanceID, uuid.Nil)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !okDel {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		writeOperatorAudit(r.Context(), pool, sess.UserID, "instance.delete", "instance", instanceID.String(), nil)
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleGetOperatorInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		instanceID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}
		ctx := r.Context()
		var (
			email            string
			name             string
			status           string
			expireAt         time.Time
			deviceLimit      int
			concurrencyLimit int
			bandwidthMbps    int
			nodeGroupID      *uuid.UUID
		)
		var loginName string
		err := pool.QueryRow(ctx, `
			SELECT u.login_name, u.email, i.name, i.status, i.expire_at,
				i.device_limit, i.concurrency_limit, i.bandwidth_mbps, i.node_group_id
			FROM instances i
			JOIN users u ON u.id = i.customer_id
			WHERE i.id = $1
		`, instanceID).Scan(&loginName, &email, &name, &status, &expireAt, &deviceLimit, &concurrencyLimit, &bandwidthMbps, &nodeGroupID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		var nodeGroupIDJSON interface{}
		if nodeGroupID != nil {
			s := strings.ToLower(nodeGroupID.String())
			nodeGroupIDJSON = s
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":                strings.ToLower(instanceID.String()),
			"customerLoginName": loginName,
			"customerEmail":     email,
			"name":             name,
			"status":           status,
			"displayStatus":    effectiveDisplayStatus(status, expireAt),
			"expireAt":         expireAt.UTC().Format(time.RFC3339Nano),
			"deviceLimit":      deviceLimit,
			"concurrencyLimit": concurrencyLimit,
			"bandwidthMbps":    bandwidthMbps,
			"nodeGroupId":      nodeGroupIDJSON,
		})
	}
}

func operatorRequireInstance(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, rdb *redis.Client) (instanceID uuid.UUID, status string, ok bool) {
	if _, okOp := requireOperator(w, r, rdb); !okOp {
		return uuid.Nil, "", false
	}
	instanceID, okParse := parsePathUUID(w, r, "id")
	if !okParse {
		return uuid.Nil, "", false
	}
	_, status, found, err := operatorLookupInstance(r.Context(), pool, instanceID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
		return uuid.Nil, "", false
	}
	if !found {
		writeJSONError(w, http.StatusNotFound, "not_found", "not found")
		return uuid.Nil, "", false
	}
	return instanceID, status, true
}

func handleGetOperatorInstanceKeys(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		instanceID, _, ok := operatorRequireInstance(w, r, pool, rdb)
		if !ok {
			return
		}
		rows, err := pool.Query(r.Context(), `
			SELECT id, prefix, created_at, revoked_at
			FROM instance_keys
			WHERE instance_id = $1
			ORDER BY created_at ASC, id ASC
		`, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()
		items := make([]instanceKeyListJSON, 0)
		for rows.Next() {
			var (
				id        uuid.UUID
				prefix    string
				createdAt time.Time
				revokedAt *time.Time
			)
			if err := rows.Scan(&id, &prefix, &createdAt, &revokedAt); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			var revokedJSON *string
			if revokedAt != nil {
				s := revokedAt.UTC().Format(time.RFC3339Nano)
				revokedJSON = &s
			}
			items = append(items, instanceKeyListJSON{
				ID:        strings.ToLower(id.String()),
				Prefix:    prefix,
				CreatedAt: createdAt.UTC().Format(time.RFC3339Nano),
				RevokedAt: revokedJSON,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"items": items})
	}
}

func handlePostOperatorInstanceKeys(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		instanceID, status, ok := operatorRequireInstance(w, r, pool, rdb)
		if !ok {
			return
		}
		var expireOK bool
		if err := pool.QueryRow(r.Context(), `
			SELECT expire_at > now() FROM instances WHERE id = $1
		`, instanceID).Scan(&expireOK); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !instanceAllowsForwardRuleMutations(status, expireOK) {
			writeForwardRuleMutationDenied(w, status, expireOK)
			return
		}
		var (
			keyID    uuid.UUID
			plain    string
			keyHash  string
			prefix   string
			inserted bool
		)
		for attempt := 0; attempt < 5; attempt++ {
			var err error
			plain, keyHash, prefix, err = instancekey.Generate()
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			err = pool.QueryRow(r.Context(), `
				INSERT INTO instance_keys (instance_id, key_hash, prefix)
				VALUES ($1, $2, $3)
				RETURNING id
			`, instanceID, keyHash, prefix).Scan(&keyID)
			if err == nil {
				inserted = true
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				_ = json.NewEncoder(w).Encode(instanceKeyCreateJSON{
					ID:     keyID.String(),
					Key:    plain,
					Prefix: prefix,
				})
				writeOperatorAudit(r.Context(), pool, sess.UserID, "instance.key.create", "instance", instanceID.String(), nil)
				return
			}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				continue
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !inserted {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
		}
	}
}

func handlePostOperatorRevokeInstanceKey(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		instanceID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}
		rawKeyID := strings.TrimSpace(r.PathValue("keyId"))
		keyID, err := uuid.Parse(rawKeyID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		var revokedAt *time.Time
		err = pool.QueryRow(r.Context(), `
			SELECT revoked_at FROM instance_keys
			WHERE id = $1 AND instance_id = $2
		`, keyID, instanceID).Scan(&revokedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if revokedAt != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, err = pool.Exec(r.Context(), `
			UPDATE instance_keys SET revoked_at = now()
			WHERE id = $1 AND instance_id = $2 AND revoked_at IS NULL
		`, keyID, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		writeOperatorAudit(r.Context(), pool, sess.UserID, "instance.key.revoke", "instance", instanceID.String(), map[string]string{"keyId": keyID.String()})
		w.WriteHeader(http.StatusNoContent)
	}
}