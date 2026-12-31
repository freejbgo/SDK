package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/nodedial"
)

type operatorNodeJSON struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Host            string   `json:"host"`
	DialAddrs       []string `json:"dialAddrs"`
	EgressIPs       []string `json:"egressIps"`
	DialAddrs6      []string `json:"dialAddrs6"`
	EgressIPs6      []string `json:"egressIps6"`
	Region          string   `json:"region"`
	ISP             string   `json:"isp"`
	SpkiSha256      *string  `json:"spkiSha256"`
	Trusted         bool     `json:"trusted"`
	GostOk          bool     `json:"gostOk"`
	LastHeartbeatAt *string  `json:"lastHeartbeatAt"`
	ListenPorts     []int    `json:"listenPorts"`
	NodeGroupName   string   `json:"nodeGroupName"`
	NodeGroupID     string   `json:"nodeGroupId"`
}

func splitNodeAddressJSON(dialRows, egressRows []string) (dialV4, dialV6, egressV4, egressV6 []string, err error) {
	dialV4 = []string{}
	dialV6 = []string{}
	egressV4 = []string{}
	egressV6 = []string{}
	if len(egressRows) != len(dialRows) {
		return nil, nil, nil, nil, fmt.Errorf("node address row mismatch")
	}
	for i, d := range dialRows {
		parsed, err := netip.ParseAddr(d)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("invalid stored dial address: %w", err)
		}
		eg := egressRows[i]
		if eg != "" {
			if _, err := netip.ParseAddr(eg); err != nil {
				return nil, nil, nil, nil, fmt.Errorf("invalid stored egress address: %w", err)
			}
		}
		if parsed.Is4() {
			dialV4 = append(dialV4, d)
			egressV4 = append(egressV4, eg)
		} else if parsed.Is6() {
			dialV6 = append(dialV6, d)
			egressV6 = append(egressV6, eg)
		} else {
			return nil, nil, nil, nil, fmt.Errorf("unsupported address family")
		}
	}
	return dialV4, dialV6, egressV4, egressV6, nil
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
			SELECT n.id, n.name, n.host, n.region, n.isp, n.spki_sha256, n.trusted, n.gost_ok,
				n.last_heartbeat_at, n.listen_ports, g.name, n.node_group_id
			FROM access_nodes n
			INNER JOIN node_groups g ON g.id = n.node_group_id
			ORDER BY n.created_at ASC, n.id ASC
		`)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		type nodeRow struct {
			id              uuid.UUID
			name            string
			host            string
			region          string
			isp             string
			nodeGroupName   string
			nodeGroupID     uuid.UUID
			spkiSha256      *string
			trusted         bool
			gostOk          bool
			lastHeartbeatAt *time.Time
			listenPorts     []int32
		}
		var nodeRows []nodeRow
		var nodeIDs []uuid.UUID
		for rows.Next() {
			var nr nodeRow
			if err := rows.Scan(&nr.id, &nr.name, &nr.host, &nr.region, &nr.isp, &nr.spkiSha256,
				&nr.trusted, &nr.gostOk, &nr.lastHeartbeatAt, &nr.listenPorts, &nr.nodeGroupName, &nr.nodeGroupID); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			nodeRows = append(nodeRows, nr)
			nodeIDs = append(nodeIDs, nr.id)
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		dials, egress, err := nodedial.AddressesForNodes(ctx, pool, nodeIDs)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		items := make([]operatorNodeJSON, 0, len(nodeRows))
		for _, nr := range nodeRows {
			d4, d6, e4, e6, splitErr := splitNodeAddressJSON(dials[nr.id], egress[nr.id])
			if splitErr != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			ports := make([]int, 0, len(nr.listenPorts))
			for _, p := range nr.listenPorts {
				ports = append(ports, int(p))
			}
			var lastHB *string
			if nr.lastHeartbeatAt != nil {
				s := nr.lastHeartbeatAt.UTC().Format(time.RFC3339Nano)
				lastHB = &s
			}
			items = append(items, operatorNodeJSON{
				ID:              nr.id.String(),
				Name:            nr.name,
				Host:            nr.host,
				DialAddrs:       d4,
				EgressIPs:       e4,
				DialAddrs6:      d6,
				EgressIPs6:      e6,
				Region:          nr.region,
				ISP:             nr.isp,
				SpkiSha256:      nr.spkiSha256,
				Trusted:         nr.trusted,
				GostOk:          nr.gostOk,
				LastHeartbeatAt: lastHB,
				ListenPorts:     ports,
				NodeGroupName:   nr.nodeGroupName,
				NodeGroupID:     nr.nodeGroupID.String(),
			})
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"items": items,
		})
	}
}