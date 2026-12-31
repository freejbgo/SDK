package bootstrap

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureSystemSettings inserts the singleton settings row when missing (e.g. partial DB restore).
func EnsureSystemSettings(ctx context.Context, pool *pgxpool.Pool) error {
	var id int
	err := pool.QueryRow(ctx, "SELECT id FROM system_settings WHERE id = 1").Scan(&id)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO system_settings (
			id, product_name, browser_title, customer_console_title, operator_console_title
		) VALUES (1, 'SDK', 'SDK', '客户后台', '运营后台')`)
	return err
}