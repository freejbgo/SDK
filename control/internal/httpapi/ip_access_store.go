package httpapi

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/geoblocks"
	"shield/control/internal/geoip"
	"shield/control/internal/ipaccess"
)

type ipAccessSnapshot struct {
	controlMode     string
	sessionMode     string
	nodeIngressMode string
	byScope         map[string]ipaccess.Policy
}

var (
	ipAccessMu   sync.RWMutex
	ipAccessSnap ipAccessSnapshot
)

func loadIPAccessSnapshot(ctx context.Context, pool *pgxpool.Pool) (ipAccessSnapshot, error) {
	var snap ipAccessSnapshot
	if err := pool.QueryRow(ctx, `
		SELECT ip_access_control_mode, ip_access_session_mode, ip_access_node_ingress_mode
		FROM system_settings WHERE id = 1
	`).Scan(&snap.controlMode, &snap.sessionMode, &snap.nodeIngressMode); err != nil {
		return snap, err
	}
	snap.byScope = map[string]ipaccess.Policy{
		ipaccess.ScopeControl:     {Mode: snap.controlMode},
		ipaccess.ScopeSession:     {Mode: snap.sessionMode},
		ipaccess.ScopeNodeIngress: {Mode: snap.nodeIngressMode},
	}
	scopeEntries := map[string][]string{
		ipaccess.ScopeControl:     nil,
		ipaccess.ScopeSession:     nil,
		ipaccess.ScopeNodeIngress: nil,
	}
	scopeGeo := map[string][]string{
		ipaccess.ScopeControl:     nil,
		ipaccess.ScopeSession:     nil,
		ipaccess.ScopeNodeIngress: nil,
	}
	rows, err := pool.Query(ctx, `SELECT scope, cidr FROM ip_access_entries ORDER BY scope, cidr`)
	if err != nil {
		return snap, err
	}
	defer rows.Close()
	for rows.Next() {
		var scope, cidr string
		if err := rows.Scan(&scope, &cidr); err != nil {
			return snap, err
		}
		scopeEntries[scope] = append(scopeEntries[scope], cidr)
	}
	if err := rows.Err(); err != nil {
		return snap, err
	}
	grows, err := pool.Query(ctx, `SELECT scope, region_code FROM ip_access_geo_entries ORDER BY scope, region_code`)
	if err != nil {
		return snap, err
	}
	defer grows.Close()
	for grows.Next() {
		var scope, code string
		if err := grows.Scan(&scope, &code); err != nil {
			return snap, err
		}
		scopeGeo[scope] = append(scopeGeo[scope], code)
	}
	if err := grows.Err(); err != nil {
		return snap, err
	}
	for scope, list := range scopeEntries {
		pol, err := ipaccess.BuildPolicy(snap.byScope[scope].Mode, list, scopeGeo[scope])
		if err != nil {
			return snap, err
		}
		snap.byScope[scope] = pol
	}
	return snap, nil
}

func refreshIPAccessCache(ctx context.Context, pool *pgxpool.Pool) error {
	snap, err := loadIPAccessSnapshot(ctx, pool)
	if err != nil {
		return err
	}
	ipAccessMu.Lock()
	ipAccessSnap = snap
	ipAccessMu.Unlock()
	return nil
}

func cachedIPPolicy(scope string) ipaccess.Policy {
	ipAccessMu.RLock()
	defer ipAccessMu.RUnlock()
	if ipAccessSnap.byScope == nil {
		return ipaccess.Policy{Mode: ipaccess.ModeOpen}
	}
	return ipAccessSnap.byScope[scope]
}

func ipAccessAllowed(scope, clientIP string) (bool, error) {
	pol := cachedIPPolicy(scope)
	country, _ := geoip.CountryISO(clientIP)
	return ipaccess.Allowed(pol, clientIP, country)
}

func ipAccessPolicyJSON(scope string) map[string]any {
	pol := cachedIPPolicy(scope)
	entries := pol.Entries
	if entries == nil {
		entries = []string{}
	}
	geo := pol.GeoRegions
	if geo == nil {
		geo = []string{}
	}
	return map[string]any{
		"mode":       pol.Mode,
		"entries":    entries,
		"geoRegions": geo,
	}
}

// ingressIPPolicyForNode merges geo regions into entries for node ipset (blacklist or whitelist).
func ingressIPPolicyForNode() map[string]any {
	pol := cachedIPPolicy(ipaccess.ScopeNodeIngress)
	entries := append([]string(nil), pol.Entries...)
	if (pol.Mode == ipaccess.ModeBlacklist || pol.Mode == ipaccess.ModeWhitelist) && len(pol.GeoRegions) > 0 {
		if extra, err := geoblocks.PrefixesForRegions(pol.GeoRegions); err == nil && len(extra) > 0 {
			entries = append(entries, extra...)
		}
	}
	if entries == nil {
		entries = []string{}
	}
	return map[string]any{
		"mode":    pol.Mode,
		"entries": entries,
	}
}