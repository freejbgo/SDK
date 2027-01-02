package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/originhost"
)

func handleGetOperatorInstanceRules(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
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
			SELECT id, name, local_port, node_port, origin_host, origin_port, created_at
			FROM forward_rules
			WHERE instance_id = $1
			ORDER BY created_at ASC, id ASC
		`, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()
		items := make([]instanceRuleJSON, 0)
		for rows.Next() {
			var (
				id         uuid.UUID
				name       string
				localPort  int
				nodePort   int
				originHost string
				originPort int
				createdAt  time.Time
			)
			if err := rows.Scan(&id, &name, &localPort, &nodePort, &originHost, &originPort, &createdAt); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items = append(items, instanceRuleJSON{
				ID:         id.String(),
				Name:       name,
				LocalPort:  localPort,
				NodePort:   nodePort,
				OriginHost: originHost,
				OriginPort: originPort,
				CreatedAt:  createdAt.UTC().Format(time.RFC3339Nano),
			})
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"items": items})
	}
}

func handlePostOperatorInstanceRules(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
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
		var body postInstanceRuleBody
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if jsonDecoderHasTrailing(dec) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		name := strings.TrimSpace(body.Name)
		if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 64 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if !validLocalRulePort(body.LocalPort) || !validOriginRulePort(body.OriginPort) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		originHost, err := originhost.Normalize(r.Context(), pool, body.OriginHost)
		if err != nil {
			writeOriginHostNormalizeError(w, err)
			return
		}
		rule, err := insertForwardRule(r.Context(), pool, instanceID, name, body.LocalPort, originHost, body.OriginPort)
		if err != nil {
			switch {
			case errors.Is(err, errRuleLimit):
				writeJSONError(w, http.StatusConflict, "rule_limit", "rule limit")
			case errors.Is(err, errLocalPortTaken):
				writeJSONError(w, http.StatusConflict, "local_port_taken", "local port taken")
			case errors.Is(err, errPortExhausted):
				writeJSONError(w, http.StatusConflict, "port_exhausted", "port exhausted")
			case errors.Is(err, errInvalidRuleBody):
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			default:
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			}
			return
		}
		writeOperatorAudit(r.Context(), pool, sess.UserID, "instance.rule.create", "instance", instanceID.String(), nil)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(rule)
	}
}

func handlePutOperatorInstanceRule(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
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
		ruleID, ok := parsePathUUID(w, r, "ruleId")
		if !ok {
			return
		}
		rawBody, err := io.ReadAll(limitRequestBody(w, r.Body))
		if err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(rawBody, &keys); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if _, ok := keys["localPort"]; ok {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if _, ok := keys["nodePort"]; ok {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		var body putInstanceRuleBody
		dec := json.NewDecoder(strings.NewReader(string(rawBody)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		name := strings.TrimSpace(body.Name)
		if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 64 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if !validOriginRulePort(body.OriginPort) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		originHost, err := originhost.Normalize(r.Context(), pool, body.OriginHost)
		if err != nil {
			writeOriginHostNormalizeError(w, err)
			return
		}
		ctx := r.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		var localPort, nodePort int
		var createdAt time.Time
		err = tx.QueryRow(ctx, `
			UPDATE forward_rules
			SET name = $3, origin_host = $4, origin_port = $5
			WHERE id = $1 AND instance_id = $2
			RETURNING local_port, node_port, created_at
		`, ruleID, instanceID, name, originHost, body.OriginPort).Scan(&localPort, &nodePort, &createdAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		writeOperatorAudit(ctx, pool, sess.UserID, "instance.rule.update", "instance", instanceID.String(), map[string]string{"ruleId": ruleID.String()})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(instanceRuleJSON{
			ID:         ruleID.String(),
			Name:       name,
			LocalPort:  localPort,
			NodePort:   nodePort,
			OriginHost: originHost,
			OriginPort: body.OriginPort,
			CreatedAt:  createdAt.UTC().Format(time.RFC3339Nano),
		})
	}
}

func handleDeleteOperatorInstanceRule(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		instanceID, _, ok := operatorRequireInstance(w, r, pool, rdb)
		if !ok {
			return
		}
		ruleID, ok := parsePathUUID(w, r, "ruleId")
		if !ok {
			return
		}
		ctx := r.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		tag, err := tx.Exec(ctx, `
			DELETE FROM forward_rules WHERE id = $1 AND instance_id = $2
		`, ruleID, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if tag.RowsAffected() == 0 {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		writeOperatorAudit(ctx, pool, sess.UserID, "instance.rule.delete", "instance", instanceID.String(), map[string]string{"ruleId": ruleID.String()})
		w.WriteHeader(http.StatusNoContent)
	}
}
