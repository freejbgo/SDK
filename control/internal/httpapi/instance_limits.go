package httpapi

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var errInstanceCapReached = errors.New("instance_cap_reached")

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
	max := 10
	if userMax != nil && *userMax > 0 {
		max = *userMax
	} else if trialMax > 0 {
		max = trialMax
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*)::int FROM instances WHERE customer_id = $1`, customerID).Scan(&n); err != nil {
		return err
	}
	if n >= max {
		return errInstanceCapReached
	}
	return nil
}