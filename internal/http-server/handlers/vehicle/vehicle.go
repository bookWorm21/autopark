package vehicle

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	vehicle_queries "autopark/internal/gen/queries/vehicle"
	"autopark/internal/pkg/auth"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// Handlers -
type Handlers struct {
	vehicleQueries Queries
}

// MakeHandlers -
func MakeHandlers(
	queries Queries,
) *Handlers {
	return &Handlers{
		vehicleQueries: queries,
	}
}

// GetByID -
func (h *Handlers) GetByID() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userID := auth.FromContext(r.Context()).UserID()

		var pgUserID pgtype.Int8
		err := pgUserID.Scan(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		vehicleIDParam := r.PathValue("id")

		vehicleID, err := strconv.ParseInt(vehicleIDParam, 10, 64)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid id %s", vehicleIDParam), http.StatusBadRequest)
			return
		}

		vehicle, err := h.vehicleQueries.GetVehicleById(ctx, vehicle_queries.GetVehicleByIdParams{
			RequestedManagerID: pgUserID,
			RequestedVehicleID: vehicleID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if vehicle == nil {
			http.Error(w, "vehicle not found", http.StatusNotFound)
			return
		}

		_, err = w.Write(vehicle)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// All -
func (h *Handlers) All() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := auth.FromContext(ctx).UserID()

		var pgUserID pgtype.Int8
		err := pgUserID.Scan(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		vehicles, err := h.vehicleQueries.GetVehiclesRaw(ctx, pgUserID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, err = w.Write(vehicles)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

// DeleteByID -
func (h *Handlers) DeleteByID() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userID := auth.FromContext(r.Context()).UserID()

		var pgUserID pgtype.Int8
		err := pgUserID.Scan(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		vehicleIDParam := r.PathValue("id")

		vehicleID, err := strconv.ParseInt(vehicleIDParam, 10, 64)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid id %s", vehicleIDParam), http.StatusBadRequest)
			return
		}

		deletedID, err := h.vehicleQueries.DeleteVehicle(ctx, vehicle_queries.DeleteVehicleParams{
			RequestedManagerID: pgUserID,
			RequestedVehicleID: vehicleID,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
				http.Error(w, "vehicle has existing dependencies", http.StatusConflict)
				return
			}

			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if deletedID == 0 {
			http.Error(w, "vehicle not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// AllModels -
func (h *Handlers) AllModels() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		vehiclesModels, err := h.vehicleQueries.GetVehiclesModelsRaw(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, err = w.Write(vehiclesModels)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
