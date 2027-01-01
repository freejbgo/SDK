package httpapi

import (
	"context"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/ipaccess"
)

type portPolicyJSON struct {
	Ports   []int    `json:"ports"`
	Mode    string   `json:"mode"`
	Entries []string `json:"entries"`
}

func ingressIPPolicyForNode(ctx context.Context, pool *pgxpool.Pool, services []heartbeatServiceJSON) map[string]any {
	platform := cachedIPPolicy(ipaccess.ScopeNodeIngress)
	platformEntries := expandNodeIngressEntries(platform)

	portsByInst := map[uuid.UUID][]int{}
	for _, svc := range services {
		id, err := uuid.Parse(strings.TrimSpace(svc.InstanceID))
		if err != nil || svc.ListenPort < 1 {
			continue
		}
		portsByInst[id] = append(portsByInst[id], svc.ListenPort)
	}

	type groupKey struct {
		mode    string
		entries string
	}
	merged := map[groupKey][]int{}
	modeByKey := map[groupKey][]string{}
	anyOverride := false

	for instID, ports := range portsByInst {
		var storedMode string
		if err := pool.QueryRow(ctx, `SELECT ip_access_node_ingress_mode FROM instances WHERE id = $1`, instID).Scan(&storedMode); err != nil {
			continue
		}
		if storedMode != ipaccess.ModeInherit && storedMode != "" {
			anyOverride = true
		}
		pol, err := instanceNodeIngressPolicy(ctx, pool, instID)
		if err != nil {
			continue
		}
		if pol.Mode == ipaccess.ModeOpen || pol.Mode == "" {
			continue
		}
		entries := expandNodeIngressEntries(pol)
		join := strings.Join(entries, "\n")
		gk := groupKey{mode: pol.Mode, entries: join}
		merged[gk] = append(merged[gk], ports...)
		modeByKey[gk] = entries
	}

	if !anyOverride && len(merged) <= 1 {
		entries := platformEntries
		if entries == nil {
			entries = []string{}
		}
		return map[string]any{
			"mode":    platform.Mode,
			"entries": entries,
		}
	}

	groups := make([]portPolicyJSON, 0, len(merged))
	for gk, portList := range merged {
		sort.Ints(portList)
		portList = dedupeInts(portList)
		ent := modeByKey[gk]
		if ent == nil {
			ent = []string{}
		}
		groups = append(groups, portPolicyJSON{
			Ports:   portList,
			Mode:    gk.mode,
			Entries: ent,
		})
	}
	sort.Slice(groups, func(i, j int) bool {
		if len(groups[i].Ports) == 0 || len(groups[j].Ports) == 0 {
			return len(groups[i].Ports) < len(groups[j].Ports)
		}
		return groups[i].Ports[0] < groups[j].Ports[0]
	})

	return map[string]any{
		"mode":         ipaccess.ModeOpen,
		"entries":      []string{},
		"portPolicies": groups,
	}
}

func dedupeInts(in []int) []int {
	if len(in) == 0 {
		return in
	}
	out := in[:1]
	for i := 1; i < len(in); i++ {
		if in[i] != out[len(out)-1] {
			out = append(out, in[i])
		}
	}
	return out
}