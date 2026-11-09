package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ca"
	"shield/control/internal/nodeaddr"
	"shield/control/internal/nodecredential"
	"shield/control/internal/nodehost"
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
			Name      string          `json:"name"`
			Host      string          `json:"host"`
			DialAddr  string          `json:"dialAddr"`
			EgressIP  string          `json:"egressIp"`
			Region    string          `json:"region"`
			ISP       string          `json:"isp"`
			DialAddr6 json.RawMessage `json:"dialAddr6"`
			EgressIP6 json.RawMessage `json:"egressIp6"`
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
		host, err := nodehost.Normalize(ctx, pool, body.Host)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		dialAddr, err := nodeaddr.Normalize(body.DialAddr)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		egressIP, err := nodeaddr.Normalize(body.EgressIP)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		d6Raw, e6Raw, invalidPair := resolveSecondAddrPair(body.DialAddr6, body.EgressIP6)
		if invalidPair {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		var dialAddr6SQL, egressIP6SQL interface{}
		if d6Raw != nil {
			d6, _ := d6Raw.(string)
			e6, _ := e6Raw.(string)
			normD6, err := nodeaddr.Normalize(d6)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			normE6, err := nodeaddr.Normalize(e6)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			parsedDial, err := netip.ParseAddr(dialAddr)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			parsedD6, err := netip.ParseAddr(normD6)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			parsedE6, err := netip.ParseAddr(normE6)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			if parsedDial.Is4() == parsedD6.Is4() {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			if parsedD6.Is4() != parsedE6.Is4() {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			dialAddr6SQL = normD6
			egressIP6SQL = normE6
		}
		parsedDial, err := netip.ParseAddr(dialAddr)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if dialAddr6SQL == nil && !parsedDial.Is4() {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		conflictCode, err := nodeCreateConflictCode(ctx, pool, name, host, dialAddr, dialAddr6SQL)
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
			err = pool.QueryRow(ctx, `
				INSERT INTO access_nodes (name, host, dial_addr, egress_ip, dial_addr6, egress_ip6, region, isp, secret_hash)
				VALUES ($1, $2, $3::inet, $4::inet, $5::inet, $6::inet, $7, $8, $9)
				RETURNING id
			`, name, host, dialAddr, egressIP, dialAddr6SQL, egressIP6SQL, region, isp, hash).Scan(&nodeID)
			if err == nil {
				secret = plain
				break
			}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				switch pgErr.ConstraintName {
				case "access_nodes_name_key":
					writeJSONError(w, http.StatusConflict, "name_taken", "name taken")
					return
				case "access_nodes_host_key":
					writeJSONError(w, http.StatusConflict, "host_taken", "host taken")
					return
				case "access_nodes_dial_addr_key", "access_nodes_dial_addr6_key":
					writeJSONError(w, http.StatusConflict, "dial_addr_taken", "dial addr taken")
					return
				case "access_nodes_secret_hash_key":
					continue
				}
			}
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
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
