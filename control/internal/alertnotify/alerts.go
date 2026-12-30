package alertnotify

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	NodeOfflineAfter   = 5 * time.Minute
	InstanceExpireWarn = 7 * 24 * time.Hour
)

type Alert struct {
	Kind          string `json:"kind"`
	Severity      string `json:"severity"`
	Summary       string `json:"summary"`
	NodeID        string `json:"nodeId,omitempty"`
	NodeName      string `json:"nodeName,omitempty"`
	InstanceID    string `json:"instanceId,omitempty"`
	InstanceName  string `json:"instanceName,omitempty"`
	CustomerLoginName string `json:"customerLoginName,omitempty"`
	CustomerEmail     string `json:"customerEmail,omitempty"`
	OccurredAt        string `json:"occurredAt"`
}

func List(ctx context.Context, pool *pgxpool.Pool) ([]Alert, error) {
	now := time.Now().UTC()
	staleBefore := now.Add(-NodeOfflineAfter)
	expireBefore := now.Add(InstanceExpireWarn)

	var items []Alert

	nodeRows, err := pool.Query(ctx, `
		SELECT id, name, COALESCE(last_heartbeat_at, 'epoch'::timestamptz)
		FROM access_nodes
		WHERE trusted = true
		  AND (last_heartbeat_at IS NULL OR last_heartbeat_at < $1)
		ORDER BY name ASC
	`, staleBefore)
	if err != nil {
		return nil, err
	}
	for nodeRows.Next() {
		var id uuid.UUID
		var name string
		var hb time.Time
		if err := nodeRows.Scan(&id, &name, &hb); err != nil {
			nodeRows.Close()
			return nil, err
		}
		at := hb
		if hb.IsZero() || hb.Year() < 1971 {
			at = now
		}
		items = append(items, Alert{
			Kind:       "node.offline",
			Severity:   "warning",
			Summary:    name,
			NodeID:     id.String(),
			NodeName:   name,
			OccurredAt: at.UTC().Format(time.RFC3339Nano),
		})
	}
	nodeRows.Close()
	if err := nodeRows.Err(); err != nil {
		return nil, err
	}

	instRows, err := pool.Query(ctx, `
		SELECT i.id, i.name, u.login_name, u.email, i.expire_at
		FROM instances i
		JOIN users u ON u.id = i.customer_id
		WHERE i.status = 'active'
		  AND i.expire_at > now()
		  AND i.expire_at <= $1
		ORDER BY i.expire_at ASC
	`, expireBefore)
	if err != nil {
		return nil, err
	}
	for instRows.Next() {
		var id uuid.UUID
		var name, loginName, email string
		var expireAt time.Time
		if err := instRows.Scan(&id, &name, &loginName, &email, &expireAt); err != nil {
			instRows.Close()
			return nil, err
		}
		items = append(items, Alert{
			Kind:              "instance.expiring",
			Severity:          "info",
			Summary:           name,
			InstanceID:        id.String(),
			InstanceName:      name,
			CustomerLoginName: loginName,
			CustomerEmail:     email,
			OccurredAt:        expireAt.UTC().Format(time.RFC3339Nano),
		})
	}
	instRows.Close()
	return items, instRows.Err()
}

func WebhookURL(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	var url string
	err := pool.QueryRow(ctx, `SELECT alert_webhook_url FROM system_settings WHERE id = 1`).Scan(&url)
	return url, err
}

type NotifyMailSettings struct {
	Enabled bool
	From    string
	To      string
}

func NotifyMail(ctx context.Context, pool *pgxpool.Pool) (NotifyMailSettings, error) {
	var s NotifyMailSettings
	err := pool.QueryRow(ctx, `
		SELECT mail_enabled, smtp_from, operator_notify_email FROM system_settings WHERE id = 1
	`).Scan(&s.Enabled, &s.From, &s.To)
	return s, err
}