package nodehost

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Resolve returns a normalized host from raw input, or an auto-generated internal name when raw is empty.
func Resolve(ctx context.Context, pool *pgxpool.Pool, raw string, plannedID uuid.UUID) (string, error) {
	if strings.TrimSpace(raw) != "" {
		return Normalize(ctx, pool, raw)
	}
	return GenerateInternal(plannedID)
}