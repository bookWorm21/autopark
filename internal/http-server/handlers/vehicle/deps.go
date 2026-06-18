package vehicle

import (
	"context"

	vehicle_queries "autopark/internal/gen/queries/vehicle"

	"github.com/jackc/pgx/v5/pgtype"
)

// Queries -
type Queries interface {
	CreateVehicle(ctx context.Context, arg vehicle_queries.CreateVehicleParams) (int64, error)
	GetVehicleById(ctx context.Context, arg vehicle_queries.GetVehicleByIdParams) ([]byte, error)
	GetVehiclesRaw(ctx context.Context, requestedManagerID pgtype.Int8) ([]byte, error)
	GetVehiclesModelsRaw(ctx context.Context) ([]byte, error)
	DeleteVehicle(ctx context.Context, arg vehicle_queries.DeleteVehicleParams) (int64, error)
	UpdateVehicle(ctx context.Context, arg vehicle_queries.UpdateVehicleParams) (int64, error)
}
