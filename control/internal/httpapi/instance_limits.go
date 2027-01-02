package httpapi

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errInstanceCapReached = errors.New("instance_cap_reached")

// Rows toward cap: only in-use applications (active, unexpired).
// Disabled frees a slot for create; re-enable runs the same cap check as create.
const countInstancesTowardCapSQL = `
	SELECT COUNT(*)::int FROM instances
	WHERE customer_id = $1
	  AND status = 'active'
	  AND expire_at > now()
`

// activateInactiveInstanceTx sets one disabled or expired (but unexpired) instance active if cap allows.
func activateInactiveInstanceTx(ctx context.Context, tx pgx.Tx, customerID, instanceID uuid.UUID) error {
	if err := assertCanCreateInstanceTx(ctx, tx, customerID); err != nil {
		return err
	}
	var updated uuid.UUID
	err := tx.QueryRow(ctx, `
		UPDATE instances SET status = 'active'
		WHERE id = $1 AND customer_id = $2
		  AND status IN ('disabled', 'expired')
		  AND expire_at > now()
		RETURNING id
	`, instanceID, customerID).Scan(&updated)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgx.ErrNoRows
		}
		return err
	}
	return nil
}

// activateInactiveInstance runs activateInactiveInstanceTx under a single committed transaction.
func activateInactiveInstance(ctx context.Context, pool *pgxpool.Pool, customerID, instanceID uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := activateInactiveInstanceTx(ctx, tx, customerID, instanceID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func effectiveMaxInstances(userMax *int, trialMax int) int {
	if userMax != nil && *userMax > 0 {
		return *userMax
	}
	if trialMax > 0 {
		return trialMax
	}
	return 10
}

// customerInstanceQuota returns how many applications the customer has and their effective cap.
func customerInstanceQuota(ctx context.Context, pool *pgxpool.Pool, customerID uuid.UUID) (count, limit int, err error) {
	var userMax *int
	var trialMax int
	err = pool.QueryRow(ctx, `
		SELECT u.max_instances, s.trial_max_instances
		FROM users u
		CROSS JOIN system_settings s
		WHERE u.id = $1 AND s.id = 1
	`, customerID).Scan(&userMax, &trialMax)
	if err != nil {
		return 0, 0, err
	}
	limit = effectiveMaxInstances(userMax, trialMax)
	err = pool.QueryRow(ctx, countInstancesTowardCapSQL, customerID).Scan(&count)
	return count, limit, err
}

// assertCanCreateInstanceTx checks cap under FOR UPDATE on the customer row (call inside your tx before INSERT).
func assertCanCreateInstanceTx(ctx context.Context, tx pgx.Tx, customerID uuid.UUID) error {
	var userMax *int
	var trialMax int
	err := tx.QueryRow(ctx, `
		SELECT u.max_instances, s.trial_max_instances
		FROM users u
		CROSS JOIN system_settings s
		WHERE u.id = $1 AND s.id = 1
		FOR UPDATE OF u
	`, customerID).Scan(&userMax, &trialMax)
	if err != nil {
		return err
	}
	max := effectiveMaxInstances(userMax, trialMax)
	var n int
	if err := tx.QueryRow(ctx, countInstancesTowardCapSQL, customerID).Scan(&n); err != nil {
		return err
	}
	if n >= max {
		return errInstanceCapReached
	}
	return nil
}