package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/forwardrules"
	"shield/control/internal/originhost"
)

type instanceRuleJSON struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	LocalPort  int    `json:"localPort"`
	NodePort   int    `json:"nodePort"`
	OriginHost string `json:"originHost"`
	OriginPort int    `json:"originPort"`
	CreatedAt  string `json:"createdAt"`
}

func instanceAllowsForwardRuleMutations(status string, expireOK bool) bool {
	return status == "active" && expireOK
}

func writeForwardRuleMutationDenied(w http.ResponseWriter, status string, expireOK bool) {
	if status == "active" && !expireOK {
		writeJSONError(w, http.StatusConflict, "instance_expired", "instance expired")
		return
	}
	writeJSONError(w, http.StatusConflict, "instance_inactive", "instance inactive")
}

type postInstanceRuleBody struct {
	Name       string `json:"name"`
	LocalPort  int    `json:"localPort"`
	OriginHost string `json:"originHost"`
	OriginPort int    `json:"originPort"`
}

type putInstanceRuleBody struct {
	Name       string `json:"name"`
	OriginHost string `json:"originHost"`
	OriginPort int    `json:"originPort"`
}

func handleGetInstanceRules(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawID := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		var found int
		err = pool.QueryRow(r.Context(), `
			SELECT 1 FROM instances WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID).Scan(&found)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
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
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"items": items,
		})
	}
}

func handlePostInstanceRules(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawID := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		var status string
		var expireOK bool
		err = pool.QueryRow(r.Context(), `
			SELECT status, expire_at > now() FROM instances WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID).Scan(&status, &expireOK)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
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

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(rule)
	}
}

func handlePutInstanceRule(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawInst := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawInst)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		rawRule := strings.TrimSpace(r.PathValue("ruleId"))
		ruleID, err := uuid.Parse(rawRule)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		var status string
		var expireOK bool
		err = pool.QueryRow(r.Context(), `
			SELECT status, expire_at > now() FROM instances WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID).Scan(&status, &expireOK)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !instanceAllowsForwardRuleMutations(status, expireOK) {
			writeForwardRuleMutationDenied(w, status, expireOK)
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

		var (
			localPort int
			nodePort  int
			createdAt time.Time
		)
		err = tx.QueryRow(ctx, `
			UPDATE forward_rules fr
			SET name = $4, origin_host = $5, origin_port = $6
			FROM instances i
			WHERE fr.id = $1 AND fr.instance_id = $2
			  AND i.id = fr.instance_id AND i.customer_id = $3
			RETURNING fr.local_port, fr.node_port, fr.created_at
		`, ruleID, instanceID, sess.UserID, name, originHost, body.OriginPort).Scan(&localPort, &nodePort, &createdAt)
		if err != nil {
			_ = tx.Rollback(ctx)
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
			_ = tx.Rollback(ctx)
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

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

func handleDeleteInstanceRule(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawInst := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawInst)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		rawRule := strings.TrimSpace(r.PathValue("ruleId"))
		ruleID, err := uuid.Parse(rawRule)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		ctx := r.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()

		var deleted uuid.UUID
		err = tx.QueryRow(ctx, `
			DELETE FROM forward_rules fr
			USING instances i
			WHERE fr.id = $1 AND fr.instance_id = $2
			  AND i.id = fr.instance_id AND i.customer_id = $3
			RETURNING fr.id
		`, ruleID, instanceID, sess.UserID).Scan(&deleted)
		if err != nil {
			_ = tx.Rollback(ctx)
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
			_ = tx.Rollback(ctx)
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func writeOriginHostNormalizeError(w http.ResponseWriter, err error) {
	if errors.Is(err, originhost.ErrLookup) {
		writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	if errors.Is(err, originhost.ErrNodeAddress) {
		writeJSONError(w, http.StatusBadRequest, "origin_is_node", "origin is node address")
		return
	}
	writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
}

func validLocalRulePort(p int) bool {
	return p >= 1024 && p <= 65535
}

func validOriginRulePort(p int) bool {
	return p >= 1024 && p <= 65535
}

const forwardRulesInsertAdvisoryLockKey int64 = 0x5348445f52554c45 // ASCII SHD_RULE

var (
	errRuleLimit       = errors.New("rule limit")
	errLocalPortTaken  = errors.New("local port taken")
	errPortExhausted   = errors.New("port exhausted")
	errInvalidRuleBody = errors.New("invalid rule body")
)

var beforeForwardRuleInsert func(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, nodePort int) error

// SetBeforeForwardRuleInsert is only for tests; it runs after node_port is chosen and before the INSERT.
func SetBeforeForwardRuleInsert(fn func(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, nodePort int) error) {
	beforeForwardRuleInsert = fn
}

// jsonDecoderHasTrailing reports whether dec has another JSON value or junk after the first value.
// A clean end-of-body (EOF) is not trailing data.
func jsonDecoderHasTrailing(dec *json.Decoder) bool {
	err := dec.Decode(&struct{}{})
	return !errors.Is(err, io.EOF)
}

func insertForwardRule(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, name string, localPort int, originHost string, originPort int) (instanceRuleJSON, error) {
	for attempt := 0; attempt < 5; attempt++ {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return instanceRuleJSON{}, err
		}

		// Global advisory lock: node_port is unique cluster-wide and MaxGlobalRules is enforced here.
		// Lighter than LOCK TABLE forward_rules for concurrent readers on other instances.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, forwardRulesInsertAdvisoryLockKey); err != nil {
			_ = tx.Rollback(ctx)
			return instanceRuleJSON{}, err
		}

		var ruleCount int
		if err := tx.QueryRow(ctx, `
			SELECT forward_rule_count FROM system_settings WHERE id = 1 FOR UPDATE
		`).Scan(&ruleCount); err != nil {
			_ = tx.Rollback(ctx)
			return instanceRuleJSON{}, err
		}
		if ruleCount >= forwardrules.MaxGlobalRules {
			_ = tx.Rollback(ctx)
			return instanceRuleJSON{}, errRuleLimit
		}

		var nodePort int
		err = tx.QueryRow(ctx, `
			SELECT p FROM generate_series($1::int, $2::int) AS p
			WHERE NOT EXISTS (SELECT 1 FROM forward_rules WHERE node_port = p)
			ORDER BY p
			LIMIT 1
		`, forwardrules.NodePortMin, forwardrules.NodePortMax).Scan(&nodePort)
		if err != nil {
			_ = tx.Rollback(ctx)
			if errors.Is(err, pgx.ErrNoRows) {
				return instanceRuleJSON{}, errPortExhausted
			}
			return instanceRuleJSON{}, err
		}

		if beforeForwardRuleInsert != nil {
			if err := beforeForwardRuleInsert(ctx, tx, instanceID, nodePort); err != nil {
				_ = tx.Rollback(ctx)
				return instanceRuleJSON{}, err
			}
		}

		var (
			ruleID    uuid.UUID
			createdAt time.Time
		)
		err = tx.QueryRow(ctx, `
			INSERT INTO forward_rules (instance_id, name, local_port, node_port, origin_host, origin_port)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, created_at
		`, instanceID, name, localPort, nodePort, originHost, originPort).Scan(&ruleID, &createdAt)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					_ = tx.Rollback(ctx)
					if strings.Contains(pgErr.ConstraintName, "local_port") {
						return instanceRuleJSON{}, errLocalPortTaken
					}
					continue
				}
				if pgErr.Code == "23514" {
					_ = tx.Rollback(ctx)
					return instanceRuleJSON{}, errInvalidRuleBody
				}
			}
			_ = tx.Rollback(ctx)
			return instanceRuleJSON{}, err
		}

		if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
			_ = tx.Rollback(ctx)
			return instanceRuleJSON{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return instanceRuleJSON{}, err
		}

		return instanceRuleJSON{
			ID:         ruleID.String(),
			Name:       name,
			LocalPort:  localPort,
			NodePort:   nodePort,
			OriginHost: originHost,
			OriginPort: originPort,
			CreatedAt:  createdAt.UTC().Format(time.RFC3339Nano),
		}, nil
	}
	return instanceRuleJSON{}, errPortExhausted
}
