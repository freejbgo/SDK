package httpapi

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// sessionQuotaDecision is whether a new bootstrap may occupy quota after replacing same device_key rows.
type sessionQuotaDecision struct {
	activeCount        int
	distinctDevices    int
	replacedSameDevice bool
	deviceLimit        int
	concurrencyLimit   int
}

func (d sessionQuotaDecision) allowsInsert() bool {
	limit := d.deviceLimit
	if limit <= 0 {
		limit = d.concurrencyLimit
	}
	if d.replacedSameDevice {
		return d.activeCount <= limit
	}
	if d.distinctDevices >= limit {
		return false
	}
	nAfter := d.activeCount + 1
	return nAfter <= limit
}

func readInstanceQuotaLimits(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID) (deviceLimit, concurrencyLimit int, err error) {
	err = tx.QueryRow(ctx, `
		SELECT device_limit, concurrency_limit FROM instances WHERE id = $1 FOR UPDATE
	`, instanceID).Scan(&deviceLimit, &concurrencyLimit)
	return deviceLimit, concurrencyLimit, err
}

func deviceKeyActiveExists(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, deviceKey string) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sessions
			WHERE instance_id = $1 AND device_key = $2 AND expire_at > now()
		)
	`, instanceID, deviceKey).Scan(&ok)
	return ok, err
}

func readActiveQuotaCounts(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID) (active, distinct int, err error) {
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM sessions
		WHERE instance_id = $1 AND expire_at > now()
	`, instanceID).Scan(&active); err != nil {
		return 0, 0, err
	}
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(DISTINCT device_key)::int FROM sessions
		WHERE instance_id = $1 AND expire_at > now()
	`, instanceID).Scan(&distinct); err != nil {
		return 0, 0, err
	}
	return active, distinct, nil
}

func loadSessionQuotaDecision(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, deviceKey string) (sessionQuotaDecision, error) {
	var d sessionQuotaDecision
	var err error
	d.deviceLimit, d.concurrencyLimit, err = readInstanceQuotaLimits(ctx, tx, instanceID)
	if err != nil {
		return d, err
	}
	d.replacedSameDevice, err = deviceKeyActiveExists(ctx, tx, instanceID, deviceKey)
	if err != nil {
		return d, err
	}
	d.activeCount, d.distinctDevices, err = readActiveQuotaCounts(ctx, tx, instanceID)
	return d, err
}

func applySessionQuotaInsert(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, deviceKey string) (sessionQuotaDecision, error) {
	d, err := loadSessionQuotaDecision(ctx, tx, instanceID, deviceKey)
	if err != nil {
		return d, err
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM sessions
		WHERE instance_id = $1 AND device_key = $2 AND expire_at > now()
	`, instanceID, deviceKey); err != nil {
		return sessionQuotaDecision{}, err
	}
	d.activeCount, d.distinctDevices, err = readActiveQuotaCounts(ctx, tx, instanceID)
	if err != nil {
		return d, err
	}
	return d, nil
}