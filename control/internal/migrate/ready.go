package migrate

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// RequireApplied checks that schema_migrations has exactly one row with version 1.
func RequireApplied(ctx context.Context, conn *pgx.Conn) error {
	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return err
	}
	defer rows.Close()
	var versions []int
	for rows.Next() {
		var ver int
		if err := rows.Scan(&ver); err != nil {
			return err
		}
		versions = append(versions, ver)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(versions) != 1 || versions[0] != 1 {
		return fmt.Errorf("schema_migrations must contain exactly one row with version 1")
	}
	return nil
}
