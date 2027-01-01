package httpapi

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/geoip"
	"shield/control/internal/ipaccess"
)

func sessionIPAccessAllowedForInstance(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, clientIP string) (bool, error) {
	pol, err := instanceSessionPolicy(ctx, pool, instanceID)
	if err != nil {
		return false, err
	}
	country, _ := geoip.CountryISO(clientIP)
	return ipaccess.Allowed(pol, clientIP, country)
}

func instanceSessionPolicy(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (ipaccess.Policy, error) {
	var mode string
	if err := pool.QueryRow(ctx, `
		SELECT ip_access_session_mode FROM instances WHERE id = $1
	`, instanceID).Scan(&mode); err != nil {
		return ipaccess.Policy{}, err
	}
	if mode == "" || mode == ipaccess.ModeInherit {
		return cachedIPPolicy(ipaccess.ScopeSession), nil
	}
	entries, err := loadInstanceIPAccessEntries(ctx, pool, instanceID)
	if err != nil {
		return ipaccess.Policy{}, err
	}
	geo, err := loadInstanceIPAccessGeo(ctx, pool, instanceID)
	if err != nil {
		return ipaccess.Policy{}, err
	}
	return ipaccess.BuildPolicy(mode, entries, geo)
}

func loadInstanceIPAccessEntries(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) ([]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT cidr FROM instance_ip_access_entries WHERE instance_id = $1 ORDER BY cidr
	`, instanceID)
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

func loadInstanceIPAccessGeo(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) ([]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT region_code FROM instance_ip_access_geo_entries WHERE instance_id = $1 ORDER BY region_code
	`, instanceID)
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

func instanceSessionPolicyJSON(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (map[string]any, error) {
	pol, err := instanceSessionPolicy(ctx, pool, instanceID)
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
	mode := pol.Mode
	if mode == "" {
		mode = ipaccess.ModeInherit
	}
	// inherit: return inherit + platform lists for UI editing convenience
	if mode != ipaccess.ModeInherit {
		return map[string]any{
			"mode":       mode,
			"entries":    entries,
			"geoRegions": geo,
		}, nil
	}
	var stored string
	if err := pool.QueryRow(ctx, `SELECT ip_access_session_mode FROM instances WHERE id = $1`, instanceID).Scan(&stored); err != nil {
		return nil, err
	}
	plat := cachedIPPolicy(ipaccess.ScopeSession)
	platEntries := plat.Entries
	if platEntries == nil {
		platEntries = []string{}
	}
	platGeo := plat.GeoRegions
	if platGeo == nil {
		platGeo = []string{}
	}
	return map[string]any{
		"mode":              ipaccess.ModeInherit,
		"entries":           []string{},
		"geoRegions":        []string{},
		"inheritsPlatform":  true,
		"platformMode":      plat.Mode,
		"platformEntries":   platEntries,
		"platformGeoRegions": platGeo,
	}, nil
}

func validInstanceSessionIPMode(m string) bool {
	switch m {
	case ipaccess.ModeInherit, ipaccess.ModeOpen, ipaccess.ModeBlacklist, ipaccess.ModeWhitelist:
		return true
	default:
		return false
	}
}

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