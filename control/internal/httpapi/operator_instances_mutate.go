package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type patchOperatorInstanceBody struct {
	ExpireAt          *string `json:"expireAt"`
	DeviceLimit       *int    `json:"deviceLimit"`
	ConcurrencyLimit  *int    `json:"concurrencyLimit"`
	BandwidthMbps     *int    `json:"bandwidthMbps"`
	NodeGroupID       *string `json:"nodeGroupId"`
	ClearNodeGroup    *bool   `json:"clearNodeGroup"`
}

func handlePatchOperatorInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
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
		instanceID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}

		var body patchOperatorInstanceBody
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		hasQuota := body.ExpireAt != nil || body.DeviceLimit != nil || body.ConcurrencyLimit != nil || body.BandwidthMbps != nil
		hasGroup := (body.ClearNodeGroup != nil && *body.ClearNodeGroup) || body.NodeGroupID != nil
		if !hasQuota && !hasGroup {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if body.ClearNodeGroup != nil && *body.ClearNodeGroup && body.NodeGroupID != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if body.DeviceLimit != nil && !trialValueOK(*body.DeviceLimit) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if body.ConcurrencyLimit != nil && !trialValueOK(*body.ConcurrencyLimit) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if body.BandwidthMbps != nil && !trialValueOK(*body.BandwidthMbps) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		var expireAt *time.Time
		if body.ExpireAt != nil {
			parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(*body.ExpireAt))
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			expireAt = &parsed
		}

		ctx := r.Context()
		var (
			name             string
			status           string
			curExpire        time.Time
			deviceLimit      int
			concurrencyLimit int
			bandwidthMbps    int
			createdAt        time.Time
		)
		err := pool.QueryRow(ctx, `
			SELECT name, status, expire_at, device_limit, concurrency_limit, bandwidth_mbps, created_at
			FROM instances WHERE id = $1
		`, instanceID).Scan(&name, &status, &curExpire, &deviceLimit, &concurrencyLimit, &bandwidthMbps, &createdAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		newExpire := curExpire
		if expireAt != nil {
			newExpire = expireAt.UTC()
		}
		if body.DeviceLimit != nil {
			deviceLimit = *body.DeviceLimit
			concurrencyLimit = deviceLimit
		} else if body.ConcurrencyLimit != nil {
			concurrencyLimit = *body.ConcurrencyLimit
			deviceLimit = concurrencyLimit
		}
		if body.BandwidthMbps != nil {
			bandwidthMbps = *body.BandwidthMbps
		}
		newStatus := status
		if status == "expired" && newExpire.After(time.Now().UTC()) {
			newStatus = "active"
		}

		if hasGroup {
			if body.ClearNodeGroup != nil && *body.ClearNodeGroup {
				_, err = pool.Exec(ctx, `UPDATE instances SET node_group_id = NULL WHERE id = $1`, instanceID)
			} else if body.NodeGroupID != nil {
				groupID, parseErr := uuid.Parse(strings.TrimSpace(*body.NodeGroupID))
				if parseErr != nil || !validateDedicatedNodeGroup(ctx, pool, groupID) {
					writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
					return
				}
				_, err = pool.Exec(ctx, `UPDATE instances SET node_group_id = $2 WHERE id = $1`, instanceID, groupID)
			}
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if _, err := pool.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
		}

		if hasQuota {
			tx, err := pool.Begin(ctx)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if newStatus == "active" && status != "active" {
				var customerID uuid.UUID
				if err := tx.QueryRow(ctx, `
					SELECT customer_id FROM instances WHERE id = $1 FOR UPDATE
				`, instanceID).Scan(&customerID); err != nil {
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
				if err := assertCanCreateInstanceTx(ctx, tx, customerID); err != nil {
					if errors.Is(err, errInstanceCapReached) {
						writeJSONError(w, http.StatusForbidden, "instance_cap_reached", "instance cap reached")
						return
					}
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
			}
			_, err = tx.Exec(ctx, `
				UPDATE instances SET
					expire_at = $2,
					device_limit = $3,
					concurrency_limit = $4,
					bandwidth_mbps = $5,
					status = $6
				WHERE id = $1
			`, instanceID, newExpire, deviceLimit, concurrencyLimit, bandwidthMbps, newStatus)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if err := tx.Commit(ctx); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
		}

		writeOperatorAudit(ctx, pool, sess.UserID, "instance.update", "instance", instanceID.String(), body)

		writeOperatorInstancePatchJSON(w, ctx, pool, instanceID, name, newStatus, deviceLimit, concurrencyLimit, bandwidthMbps, createdAt, newExpire)
	}
}

func writeOperatorInstancePatchJSON(
	w http.ResponseWriter,
	ctx context.Context,
	pool *pgxpool.Pool,
	instanceID uuid.UUID,
	name, status string,
	deviceLimit, concurrencyLimit, bandwidthMbps int,
	createdAt, expireAt time.Time,
) {
	var nodeGroupID *uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT node_group_id FROM instances WHERE id = $1`, instanceID).Scan(&nodeGroupID); err != nil {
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
	_ = json.NewEncoder(w).Encode(struct {
		instanceJSON
		NodeGroupID interface{} `json:"nodeGroupId"`
	}{
		instanceJSON: instanceFromRow(instanceID, name, status, deviceLimit, concurrencyLimit, bandwidthMbps, createdAt, expireAt),
		NodeGroupID:  nodeGroupIDJSON,
	})
}

func handlePostOperatorInstanceDisable(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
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
		ctx := r.Context()
		var status string
		err := pool.QueryRow(ctx, `SELECT status FROM instances WHERE id = $1`, instanceID).Scan(&status)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if status == "expired" {
			writeJSONError(w, http.StatusConflict, "instance_inactive", "instance inactive")
			return
		}
		if status == "disabled" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, err = pool.Exec(ctx, `UPDATE instances SET status = 'disabled' WHERE id = $1`, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		writeOperatorAudit(ctx, pool, sess.UserID, "instance.disable", "instance", instanceID.String(), nil)
		w.WriteHeader(http.StatusNoContent)
	}
}

func handlePostOperatorInstanceEnable(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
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
		ctx := r.Context()
		var status string
		var expireOK bool
		var customerID uuid.UUID
		err := pool.QueryRow(ctx, `
			SELECT status, expire_at > now(), customer_id FROM instances WHERE id = $1
		`, instanceID).Scan(&status, &expireOK, &customerID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if status == "active" {
			if !expireOK {
				writeJSONError(w, http.StatusConflict, "instance_expired", "instance expired")
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if !expireOK {
			writeJSONError(w, http.StatusConflict, "instance_expired", "instance expired")
			return
		}
		if err := activateInactiveInstance(ctx, pool, customerID, instanceID); err != nil {
			if errors.Is(err, errInstanceCapReached) {
				writeJSONError(w, http.StatusForbidden, "instance_cap_reached", "instance cap reached")
				return
			}
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusConflict, "instance_inactive", "instance inactive")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		writeOperatorAudit(ctx, pool, sess.UserID, "instance.enable", "instance", instanceID.String(), nil)
		w.WriteHeader(http.StatusNoContent)
	}
}

func parsePathUUID(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	rawID := strings.TrimSpace(r.PathValue(key))
	instanceID, err := uuid.Parse(rawID)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", "not found")
		return uuid.Nil, false
	}
	return instanceID, true
}