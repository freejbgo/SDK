package migrate

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// RequireApplied checks that all embedded migrations through the latest version are applied.
func RequireApplied(ctx context.Context, conn *pgx.Conn) error {
	required, err := loadMigrations()
	if err != nil {
		return err
	}
	if len(required) == 0 {
		return fmt.Errorf("no migrations defined")
	}
	latest := required[len(required)-1].version

	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return err
	}
	defer rows.Close()
	applied := map[int]bool{}
	for rows.Next() {
		var ver int
		if err := rows.Scan(&ver); err != nil {
			return err
		}
		applied[ver] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, m := range required {
		if !applied[m.version] {
			return fmt.Errorf("schema_migrations missing version %d", m.version)
		}
	}
	if !applied[latest] {
		return fmt.Errorf("schema_migrations must include version %d", latest)
	}
	return nil
}
