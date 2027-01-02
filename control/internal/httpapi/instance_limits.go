package httpapi

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errInstanceCapReached = errors.New("instance_cap_reached")

// Rows toward cap: disabled always counts; active only while expire_at > now().
// status=expired never counts. Past-due active rows are excluded even before instanceexpire scan runs.
const countInstancesTowardCapSQL = `
	SELECT COUNT(*)::int FROM instances
	WHERE customer_id = $1
	  AND (
	    status = 'disabled'
	    OR (status = 'active' AND expire_at > now())
	  )
`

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