package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/nodegroup"
	"shield/control/internal/nodedial"
)

func handlePatchOperatorNode(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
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
		nodeID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}

		var body struct {
			Name       string   `json:"name"`
			DialAddrs  []string `json:"dialAddrs"`
			EgressIPs  []string `json:"egressIps"`
			Region     string   `json:"region"`
			ISP        string   `json:"isp"`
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

		addrs, err := nodedial.ParseCreate(body.DialAddrs, body.DialAddrs6, body.EgressIPs, body.EgressIPs6)
		if err != nil {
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
		var host string
		err = pool.QueryRow(ctx, `SELECT host FROM access_nodes WHERE id = $1`, nodeID).Scan(&host)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		conflictCode, err := nodeUpdateConflictCode(ctx, pool, nodeID, name, addrs.AllDialAddrs())
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if conflictCode != "" {
			switch conflictCode {
			case "name_taken":
				writeJSONError(w, http.StatusConflict, "name_taken", "name taken")
			case "dial_addr_taken":
				writeJSONError(w, http.StatusConflict, "dial_addr_taken", "dial addr taken")
			default:
				writeJSONError(w, http.StatusConflict, conflictCode, conflictCode)
			}
			return
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()

		tag, err := tx.Exec(ctx, `
			UPDATE access_nodes SET name = $1, region = $2, isp = $3, node_group_id = $4 WHERE id = $5
		`, name, region, isp, nodeGroupID, nodeID)
		if err != nil {
			if handled := writeNodeInsertConflict(w, err); handled {
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if tag.RowsAffected() == 0 {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		if err := nodedial.ReplaceAddresses(ctx, tx, nodeID, addrs); err != nil {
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

		writeOperatorAudit(ctx, pool, sess.UserID, "node.update", "node", nodeID.String(), map[string]string{
			"host": host,
		})

		w.WriteHeader(http.StatusNoContent)
	}
}