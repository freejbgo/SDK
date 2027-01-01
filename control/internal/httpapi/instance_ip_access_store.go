package httpapi

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/geoblocks"
	"shield/control/internal/geoip"
	"shield/control/internal/ipaccess"
)

func sessionIPAccessAllowedForInstance(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, clientIP string) (bool, error) {
	pol, err := instanceEffectivePolicy(ctx, pool, instanceID, instanceIPScopeSession)
	if err != nil {
		return false, err
	}
	country, _ := geoip.CountryISO(clientIP)
	return ipaccess.Allowed(pol, clientIP, country)
}

func instanceSessionPolicy(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (ipaccess.Policy, error) {
	return instanceEffectivePolicy(ctx, pool, instanceID, instanceIPScopeSession)
}

func instanceNodeIngressPolicy(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (ipaccess.Policy, error) {
	return instanceEffectivePolicy(ctx, pool, instanceID, instanceIPScopeNodeIngress)
}

func instanceEffectivePolicy(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, scope string) (ipaccess.Policy, error) {
	cfg, ok := instanceIPScopeConfigFor(scope)
	if !ok {
		return ipaccess.Policy{}, fmt.Errorf("unknown instance ip scope")
	}
	var mode string
	q := fmt.Sprintf(`SELECT %s FROM instances WHERE id = $1`, cfg.instanceModeCol)
	if err := pool.QueryRow(ctx, q, instanceID).Scan(&mode); err != nil {
		return ipaccess.Policy{}, err
	}
	if mode == "" || mode == ipaccess.ModeInherit {
		return cachedIPPolicy(cfg.platformScope), nil
	}
	entries, err := loadInstanceIPAccessEntries(ctx, pool, instanceID, scope)
	if err != nil {
		return ipaccess.Policy{}, err
	}
	geo, err := loadInstanceIPAccessGeo(ctx, pool, instanceID, scope)
	if err != nil {
		return ipaccess.Policy{}, err
	}
	return ipaccess.BuildPolicy(mode, entries, geo)
}

func expandNodeIngressEntries(pol ipaccess.Policy) []string {
	entries := append([]string(nil), pol.Entries...)
	if (pol.Mode == ipaccess.ModeBlacklist || pol.Mode == ipaccess.ModeWhitelist) && len(pol.GeoRegions) > 0 {
		if extra, err := geoblocks.PrefixesForRegions(pol.GeoRegions); err == nil && len(extra) > 0 {
			entries = append(entries, extra...)
		}
	}
	return entries
}

func loadInstanceIPAccessEntries(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, scope string) ([]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT cidr FROM instance_ip_access_entries WHERE instance_id = $1 AND scope = $2 ORDER BY cidr
	`, instanceID, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var cidr string
		if err := rows.Scan(&cidr); err != nil {
			return nil, err
		}
		out = append(out, cidr)
	}
	return out, rows.Err()
}

func loadInstanceIPAccessGeo(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, scope string) ([]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT region_code FROM instance_ip_access_geo_entries WHERE instance_id = $1 AND scope = $2 ORDER BY region_code
	`, instanceID, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		out = append(out, code)
	}
	return out, rows.Err()
}

func instanceScopedPolicyJSON(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, scope string) (map[string]any, error) {
	cfg, ok := instanceIPScopeConfigFor(scope)
	if !ok {
		return nil, fmt.Errorf("unknown scope")
	}
	pol, err := instanceEffectivePolicy(ctx, pool, instanceID, scope)
	if err != nil {
		return nil, err
	}
	entries := pol.Entries
	if entries == nil {
		entries = []string{}
	}
	geo := pol.GeoRegions
	if geo == nil {
		geo = []string{}
	}
	var stored string
	q := fmt.Sprintf(`SELECT %s FROM instances WHERE id = $1`, cfg.instanceModeCol)
	if err := pool.QueryRow(ctx, q, instanceID).Scan(&stored); err != nil {
		return nil, err
	}
	if stored != ipaccess.ModeInherit && stored != "" {
		return map[string]any{
			"mode":       stored,
			"entries":    entries,
			"geoRegions": geo,
		}, nil
	}
	plat := cachedIPPolicy(cfg.platformScope)
	platEntries := plat.Entries
	if platEntries == nil {
		platEntries = []string{}
	}
	platGeo := plat.GeoRegions
	if platGeo == nil {
		platGeo = []string{}
	}
	return map[string]any{
		"mode":               ipaccess.ModeInherit,
		"entries":            []string{},
		"geoRegions":         []string{},
		"inheritsPlatform":   true,
		"platformMode":       plat.Mode,
		"platformEntries":    platEntries,
		"platformGeoRegions": platGeo,
	}, nil
}

func instanceSessionPolicyJSON(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (map[string]any, error) {
	return instanceScopedPolicyJSON(ctx, pool, instanceID, instanceIPScopeSession)
}

func instanceNodeIngressPolicyJSON(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (map[string]any, error) {
	return instanceScopedPolicyJSON(ctx, pool, instanceID, instanceIPScopeNodeIngress)
}

func validInstanceScopedIPMode(m string) bool {
	switch m {
	case ipaccess.ModeInherit, ipaccess.ModeOpen, ipaccess.ModeBlacklist, ipaccess.ModeWhitelist:
		return true
	default:
		return false
	}
}

func validInstanceSessionIPMode(m string) bool { return validInstanceScopedIPMode(m) }

func instanceExists(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (bool, error) {
	var n int
	err := pool.QueryRow(ctx, `SELECT 1 FROM instances WHERE id = $1`, instanceID).Scan(&n)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func customerOwnsInstance(ctx context.Context, pool *pgxpool.Pool, instanceID, customerID uuid.UUID) (bool, error) {
	var n int
	err := pool.QueryRow(ctx, `
		SELECT 1 FROM instances WHERE id = $1 AND customer_id = $2
	`, instanceID, customerID).Scan(&n)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}