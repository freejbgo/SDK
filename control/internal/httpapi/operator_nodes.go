package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ca"
	"shield/control/internal/nodecredential"
	"shield/control/internal/nodehost"
	"shield/control/internal/nodegroup"
	"shield/control/internal/nodedial"
)

func handlePostOperatorNodes(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		var body struct {
			Name        string   `json:"name"`
			Host        string   `json:"host"`
			DialAddrs   []string `json:"dialAddrs"`
			EgressIPs   []string `json:"egressIps"`
			Region      string   `json:"region"`
			ISP         string   `json:"isp"`
			DialAddrs6  []string `json:"dialAddrs6"`
			EgressIPs6  []string `json:"egressIps6"`
			NodeGroupID string   `json:"nodeGroupId"`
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

		name := strings.TrimSpace(body.Name)
		region := strings.TrimSpace(body.Region)
		isp := strings.TrimSpace(body.ISP)
		if name == "" || region == "" {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if utf8.RuneCountInString(name) > 64 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if utf8.RuneCountInString(region) > 32 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if utf8.RuneCountInString(isp) > 32 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		ctx := r.Context()
		nodeGroupID := nodegroup.PublicGroupID
		if raw := strings.TrimSpace(body.NodeGroupID); raw != "" {
			resolved, err := resolveNodeGroupID(ctx, pool, raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			if !validateDedicatedNodeGroup(ctx, pool, resolved) {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			nodeGroupID = resolved
		}
		plannedID := uuid.New()
		host, err := nodehost.Resolve(ctx, pool, body.Host, plannedID)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		addrs, err := nodedial.ParseCreate(body.DialAddrs, body.DialAddrs6, body.EgressIPs, body.EgressIPs6)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		conflictCode, err := nodeCreateConflictCode(ctx, pool, name, host, addrs.AllDialAddrs())
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if conflictCode != "" {
			switch conflictCode {
			case "name_taken":
				writeJSONError(w, http.StatusConflict, "name_taken", "name taken")
			case "host_taken":
				writeJSONError(w, http.StatusConflict, "host_taken", "host taken")
			case "dial_addr_taken":
				writeJSONError(w, http.StatusConflict, "dial_addr_taken", "dial addr taken")
			default:
				writeJSONError(w, http.StatusConflict, conflictCode, conflictCode)
			}
			return
		}

		caBase, err := ca.Dir()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		var now time.Time
		if err := pool.QueryRow(ctx, "SELECT now()").Scan(&now); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		certPEM, keyPEM, err := ca.IssueNodeServerCert(caBase, host, now)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		var nodeID uuid.UUID
		var secret string
		for attempt := 0; attempt < 5; attempt++ {
			plain, hash, err := nodecredential.Generate()
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}

			tx, err := pool.Begin(ctx)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			err = tx.QueryRow(ctx, `
				INSERT INTO access_nodes (name, host, region, isp, secret_hash, node_group_id)
				VALUES ($1, $2, $3, $4, $5, $6)
				RETURNING id
			`, name, host, region, isp, hash, nodeGroupID).Scan(&nodeID)
			if err != nil {
				_ = tx.Rollback(ctx)
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "access_nodes_secret_hash_key" {
					continue
				}
				if handled := writeNodeInsertConflict(w, err); handled {
					return
				}
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if err := nodedial.InsertAddresses(ctx, tx, nodeID, addrs); err != nil {
				_ = tx.Rollback(ctx)
				if handled := writeNodeInsertConflict(w, err); handled {
					return
				}
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if err := tx.Commit(ctx); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			secret = plain
			break
		}
		if secret == "" {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"id":            nodeID.String(),
			"secret":        secret,
			"serverCertPem": string(certPEM),
			"serverKeyPem":  string(keyPEM),
		})
	}
}

func writeNodeInsertConflict(w http.ResponseWriter, err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	switch pgErr.ConstraintName {
	case "access_nodes_name_key":
		writeJSONError(w, http.StatusConflict, "name_taken", "name taken")
	case "access_nodes_host_key":
		writeJSONError(w, http.StatusConflict, "host_taken", "host taken")
	case "node_dial_addresses_addr_key":
		writeJSONError(w, http.StatusConflict, "dial_addr_taken", "dial addr taken")
	case "access_nodes_secret_hash_key":
		return false
	default:
		writeJSONError(w, http.StatusConflict, "conflict", "conflict")
	}
	return true
}