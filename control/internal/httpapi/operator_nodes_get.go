package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type operatorNodeJSON struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Host              string  `json:"host"`
	DialAddr          string  `json:"dialAddr"`
	EgressIP          string  `json:"egressIp"`
	DialAddr6         *string `json:"dialAddr6"`
	EgressIP6         *string `json:"egressIp6"`
	Region            string  `json:"region"`
	ISP               string  `json:"isp"`
	SpkiSha256        *string `json:"spkiSha256"`
	Trusted           bool    `json:"trusted"`
	GostOk            bool    `json:"gostOk"`
	LastHeartbeatAt   *string `json:"lastHeartbeatAt"`
	ListenPorts       []int   `json:"listenPorts"`
}

func handleGetOperatorNodes(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		ctx := r.Context()
		rows, err := pool.Query(ctx, `
			SELECT id, name, host, host(dial_addr), host(egress_ip),
				CASE WHEN dial_addr6 IS NULL THEN NULL::text ELSE host(dial_addr6) END,
				CASE WHEN egress_ip6 IS NULL THEN NULL::text ELSE host(egress_ip6) END,
				region, isp, spki_sha256, trusted, gost_ok,
				last_heartbeat_at, listen_ports
			FROM access_nodes
			ORDER BY created_at ASC, id ASC
		`)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		items := make([]operatorNodeJSON, 0)
		for rows.Next() {
			var (
				id              uuid.UUID
				name            string
				host            string
				dialAddr        string
				egressIP        string
				dialAddr6       *string
				egressIP6       *string
				region          string
				isp             string
				spkiSha256      *string
				trusted         bool
				gostOk          bool
				lastHeartbeatAt *time.Time
				listenPorts     []int32
			)
			if err := rows.Scan(&id, &name, &host, &dialAddr, &egressIP,
				&dialAddr6, &egressIP6, &region, &isp, &spkiSha256, &trusted, &gostOk,
				&lastHeartbeatAt, &listenPorts); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			ports := make([]int, 0, len(listenPorts))
			for _, p := range listenPorts {
				ports = append(ports, int(p))
			}
			var lastHB *string
			if lastHeartbeatAt != nil {
				s := lastHeartbeatAt.UTC().Format(time.RFC3339Nano)
				lastHB = &s
			}
			items = append(items, operatorNodeJSON{
				ID:              id.String(),
				Name:            name,
				Host:            host,
				DialAddr:        dialAddr,
				EgressIP:        egressIP,
				DialAddr6:       dialAddr6,
				EgressIP6:       egressIP6,
				Region:          region,
				ISP:             isp,
				SpkiSha256:      spkiSha256,
				Trusted:         trusted,
				GostOk:          gostOk,
				LastHeartbeatAt: lastHB,
				ListenPorts:     ports,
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
