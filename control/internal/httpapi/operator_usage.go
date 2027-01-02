package httpapi

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type operatorUsageSummaryJSON struct {
	InstanceCount     int  `json:"instanceCount"`
	ActiveSessions    int  `json:"activeSessions"`
	BandwidthMeasured bool `json:"bandwidthMeasured"`
}

type operatorUsageRowJSON struct {
	InstanceID        string `json:"instanceId"`
	CustomerLoginName string `json:"customerLoginName"`
	CustomerEmail     string `json:"customerEmail"`
	InstanceName      string `json:"instanceName"`
	Status            string `json:"status"`
	ActiveSessions    int    `json:"activeSessions"`
	ActiveDevices     int    `json:"activeDevices"`
	DeviceLimit       int    `json:"deviceLimit"`
	ConcurrencyLimit  int    `json:"concurrencyLimit"`
	BandwidthMbps     int    `json:"bandwidthMbps"`
	BandwidthUsedMbps *int   `json:"bandwidthUsedMbps"`
}

type operatorUsageResponseJSON struct {
	Summary operatorUsageSummaryJSON `json:"summary"`
	Items   []operatorUsageRowJSON   `json:"items"`
}

func handleGetOperatorUsage(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		items, err := queryOperatorUsageRows(r.Context(), pool)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		sum := operatorUsageSummaryJSON{BandwidthMeasured: false}
		for _, row := range items {
			sum.InstanceCount++
			sum.ActiveSessions += row.ActiveSessions
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(operatorUsageResponseJSON{
			Summary: sum,
			Items:   items,
		})
	}
}

func handleGetOperatorUsageExport(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		items, err := queryOperatorUsageRows(r.Context(), pool)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="shield-usage.csv"`)
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{
			"customer_login",
			"customer_email",
			"instance_name",
			"status",
			"active_sessions",
			"active_devices",
			"device_limit",
			"bandwidth_mbps",
			"bandwidth_used_mbps",
		})
		for _, row := range items {
			used := ""
			_ = cw.Write([]string{
				row.CustomerLoginName,
				row.CustomerEmail,
				row.InstanceName,
				row.Status,
				strconv.Itoa(row.ActiveSessions),
				strconv.Itoa(row.ActiveDevices),
				strconv.Itoa(row.DeviceLimit),
				strconv.Itoa(row.BandwidthMbps),
				used,
			})
		}
		cw.Flush()
	}
}

func queryOperatorUsageRows(ctx context.Context, pool *pgxpool.Pool) ([]operatorUsageRowJSON, error) {
	rows, err := pool.Query(ctx, `
		SELECT i.id, u.login_name, u.email, i.name, i.status,
			i.device_limit, i.bandwidth_mbps,
			COALESCE(s.active_sessions, 0)::int,
			COALESCE(s.active_devices, 0)::int
		FROM instances i
		JOIN users u ON u.id = i.customer_id
		LEFT JOIN (
			SELECT instance_id,
				COUNT(*) AS active_sessions,
				COUNT(DISTINCT device_key) AS active_devices
			FROM sessions
			WHERE expire_at > now()
			GROUP BY instance_id
		) s ON s.instance_id = i.id
		ORDER BY u.login_name ASC, u.email ASC, i.name ASC, i.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []operatorUsageRowJSON
	for rows.Next() {
		var (
			id                 uuid.UUID
			loginName, email, name, st string
			device, bw         int
			active, activeDev  int
		)
		if err := rows.Scan(&id, &loginName, &email, &name, &st, &device, &bw, &active, &activeDev); err != nil {
			return nil, err
		}
		items = append(items, operatorUsageRowJSON{
			InstanceID:        id.String(),
			CustomerLoginName: loginName,
			CustomerEmail:     email,
			InstanceName:      name,
			Status:            st,
			ActiveSessions:    active,
			ActiveDevices:     activeDev,
			DeviceLimit:       device,
			ConcurrencyLimit:  device, // legacy JSON field; product cap is device_limit only
			BandwidthMbps:     bw,
			BandwidthUsedMbps: nil,
		})
	}
	return items, rows.Err()
}