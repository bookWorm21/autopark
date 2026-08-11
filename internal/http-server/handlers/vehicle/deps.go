package vehicle

import (
	"context"

	vehicle_queries "autopark/internal/gen/queries/vehicle"

	"github.com/jackc/pgx/v5/pgtype"
)

// QueryParamCursor - имя query-параметра для курсора.
const QueryParamCursor = "cursor"

// QueryParamLimit - имя query-параметра для лимита.
const QueryParamLimit = "limit"

// Queries -
type Queries interface {
	CreateVehicle(ctx context.Context, arg vehicle_queries.CreateVehicleParams) (int64, error)
	GetVehicleById(ctx context.Context, arg vehicle_queries.GetVehicleByIdParams) ([]byte, error)
	GetVehiclesRaw(ctx context.Context, requestedManagerID pgtype.Int8) ([]byte, error)
	GetVehiclesRawCursor(ctx context.Context, arg vehicle_queries.GetVehiclesRawCursorParams) ([][]byte, error)
	GetVehiclesModelsRaw(ctx context.Context) ([]byte, error)
	DeleteVehicle(ctx context.Context, arg vehicle_queries.DeleteVehicleParams) (int64, error)
	UpdateVehicle(ctx context.Context, arg vehicle_queries.UpdateVehicleParams) (int64, error)
}
