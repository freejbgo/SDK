package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/forwardrules"
	"shield/control/internal/ipaccess"
	"shield/control/internal/nodecredential"
)

const nodeSecretHeader = "X-Node-Secret"

type heartbeatRequest struct {
	ConfigEpoch     int64
	GostOK          bool
	ListeningPorts  []int
	SpkiSha256      string
	SpkiUpdateValue string
}

func handlePostNodeHeartbeat(pool *pgxpool.Pool, _ *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		plainSecret := r.Header.Get(nodeSecretHeader)
		if plainSecret == "" {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		hash := nodecredential.HashPlaintext(plainSecret)
		ctx := r.Context()
		var nodeID uuid.UUID
		err := pool.QueryRow(ctx, `SELECT id FROM access_nodes WHERE secret_hash = $1`, hash).Scan(&nodeID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}

		gate := nodeHeartbeatGateFor(nodeID)
		ticket := gate.acquire()
		if NodeHeartbeatTestAfterLock != nil {
			NodeHeartbeatTestAfterLock(nodeID)
		}
		defer gate.release()

		reqBody, err := parseHeartbeatBody(w, r)
		if err != nil {
			if isRequestBodyTooLarge(err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		listenPorts := normalizeListenPorts(reqBody.ListeningPorts)

		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()

		var lockRow int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE id = $1 FOR UPDATE`, nodeID).Scan(&lockRow); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		skipWrite := gate.shouldSkip(ticket)
		if !skipWrite {
			if NodeHeartbeatTestBeforeWrite != nil {
				NodeHeartbeatTestBeforeWrite(nodeID)
			}

			var storedSPKI *string
			var trusted bool
			if err := tx.QueryRow(ctx, `SELECT spki_sha256, trusted FROM access_nodes WHERE id = $1`, nodeID).
				Scan(&storedSPKI, &trusted); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}

			storedNorm := normalizedStoredSPKI(storedSPKI)
			newTrusted := trusted
			spkiChanged := false
			if reqBody.SpkiUpdateValue != "" {
				if storedNorm != "" && storedNorm != reqBody.SpkiUpdateValue {
					newTrusted = false
					spkiChanged = true
				}
			}

			var spkiArg any
			if reqBody.SpkiUpdateValue == "" {
				spkiArg = nil
			} else {
				spkiArg = reqBody.SpkiUpdateValue
			}

			if spkiChanged {
				if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
			}

			if _, err := tx.Exec(ctx, `
				UPDATE access_nodes SET
					last_heartbeat_at = now(),
					gost_ok = $2,
					listen_ports = $3,
					spki_sha256 = CASE WHEN $4::text IS NULL THEN spki_sha256 ELSE $4::text END,
					trusted = $5
				WHERE id = $1`,
				nodeID, reqBody.GostOK, listenPorts, spkiArg, newTrusted); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
		}

		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		var configEpoch int64
		if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&configEpoch); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		services, err := loadHeartbeatServices(ctx, pool, nodeID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := refreshIPAccessCache(ctx, pool); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"configEpoch":     configEpoch,
			"services":        services,
			"ingressIpPolicy": ipAccessPolicyJSON(ipaccess.ScopeNodeIngress),
		})
	}
}

func parseHeartbeatBody(w http.ResponseWriter, r *http.Request) (*heartbeatRequest, error) {
	var raw map[string]json.RawMessage
	dec := json.NewDecoder(limitRequestBody(w, r.Body))
	if err := dec.Decode(&raw); err != nil {
		if writeBodyTooLargeIfNeeded(w, err) {
			return nil, errRequestBodyTooLarge
		}
		return nil, err
	}
	required := []string{"configEpoch", "gostOk", "listeningPorts", "spkiSha256"}
	for _, key := range required {
		if _, ok := raw[key]; !ok {
			return nil, errors.New("missing field")
		}
	}
	if dec.More() {
		return nil, errors.New("trailing json")
	}

	configEpoch, err := parseHeartbeatIntField(raw["configEpoch"])
	if err != nil {
		return nil, err
	}

	gostOK, err := parseHeartbeatBoolField(raw["gostOk"])
	if err != nil {
		return nil, err
	}

	ports, err := parseHeartbeatPortsField(raw["listeningPorts"])
	if err != nil {
		return nil, err
	}

	spkiRaw, err := parseHeartbeatStringField(raw["spkiSha256"])
	if err != nil {
		return nil, err
	}
	spkiNorm := strings.ToLower(strings.TrimSpace(spkiRaw))
	if spkiNorm != "" {
		if len(spkiNorm) != 64 {
			return nil, errors.New("spki length")
		}
		for _, c := range spkiNorm {
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				return nil, errors.New("spki hex")
			}
		}
	}

	out := &heartbeatRequest{
		ConfigEpoch:    configEpoch,
		GostOK:         gostOK,
		ListeningPorts: ports,
		SpkiSha256:     spkiNorm,
	}
	if spkiNorm != "" {
		out.SpkiUpdateValue = spkiNorm
	}
	return out, nil
}

func normalizedStoredSPKI(stored *string) string {
	if stored == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(*stored))
}

func parseHeartbeatIntField(raw json.RawMessage) (int64, error) {
	var n json.Number
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, err
	}
	if strings.Contains(n.String(), ".") || strings.Contains(strings.ToLower(n.String()), "e") {
		return 0, errors.New("non-integer")
	}
	return n.Int64()
}

func parseHeartbeatBoolField(raw json.RawMessage) (bool, error) {
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return false, err
	}
	return v, nil
}

func parseHeartbeatStringField(raw json.RawMessage) (string, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	return s, nil
}

func parseHeartbeatPortsField(raw json.RawMessage) ([]int, error) {
	if string(raw) == "null" {
		return nil, errors.New("null ports")
	}
	var elems []json.RawMessage
	if err := json.Unmarshal(raw, &elems); err != nil {
		return nil, err
	}
	out := make([]int, 0, len(elems))
	for _, elem := range elems {
		var n json.Number
		if err := json.Unmarshal(elem, &n); err != nil {
			return nil, err
		}
		if strings.Contains(n.String(), ".") || strings.Contains(strings.ToLower(n.String()), "e") {
			return nil, errors.New("non-integer port")
		}
		p, err := n.Int64()
		if err != nil {
			return nil, err
		}
		out = append(out, int(p))
	}
	return out, nil
}

func normalizeListenPorts(ports []int) []int {
	seen := make(map[int]struct{})
	for _, p := range ports {
		if !forwardrules.NodePortOK(p) {
			continue
		}
		seen[p] = struct{}{}
	}
	out := make([]int, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Ints(out)
	return out
}
