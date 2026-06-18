package driver

import (
	"context"

	"autopark/internal/gen/queries/driver"

	"github.com/jackc/pgx/v5/pgtype"
)

// Queries -
type Queries interface {
	GetDriverById(ctx context.Context, arg driver_queries.GetDriverByIdParams) ([]byte, error)
	GetDriversRaw(ctx context.Context, requestedManagerID pgtype.Int8) ([]byte, error)
}
