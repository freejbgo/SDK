package httpapi

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"shield/control/internal/ipaccess"
)

func saveInstanceScopedIPAccess(
	ctx context.Context,
	tx pgx.Tx,
	instanceID uuid.UUID,
	scope string,
	mode string,
	cidrs, geo []string,
) error {
	cfg, ok := instanceIPScopeConfigFor(scope)
	if !ok {
		return fmt.Errorf("unknown scope")
	}
	upd := fmt.Sprintf(`UPDATE instances SET %s = $2 WHERE id = $1`, cfg.instanceModeCol)
	if _, err := tx.Exec(ctx, upd, instanceID, mode); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM instance_ip_access_entries WHERE instance_id = $1 AND scope = $2`, instanceID, scope); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM instance_ip_access_geo_entries WHERE instance_id = $1 AND scope = $2`, instanceID, scope); err != nil {
		return err
	}
	if mode == ipaccess.ModeInherit || mode == ipaccess.ModeOpen {
		return nil
	}
	for _, cidr := range cidrs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO instance_ip_access_entries (instance_id, scope, cidr) VALUES ($1, $2, $3)
		`, instanceID, scope, cidr); err != nil {
			return err
		}
	}
	for _, code := range geo {
		if _, err := tx.Exec(ctx, `
			INSERT INTO instance_ip_access_geo_entries (instance_id, scope, region_code) VALUES ($1, $2, $3)
		`, instanceID, scope, code); err != nil {
			return err
		}
	}
	return nil
}