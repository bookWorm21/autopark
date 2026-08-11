package driver

import (
	"fmt"
	"net/http"
	"strconv"

	driver_queries "autopark/internal/gen/queries/driver"
	"autopark/internal/pkg/auth"

	"github.com/jackc/pgx/v5/pgtype"
)

// Handlers -
type Handlers struct {
	driverQueries Queries
}

// MakeHandlers -
func MakeHandlers(
	queries Queries,
) *Handlers {
	return &Handlers{
		driverQueries: queries,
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

		driverIDParam := r.PathValue("id")

		driverID, err := strconv.ParseInt(driverIDParam, 10, 64)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid id %s", driverIDParam), http.StatusBadRequest)
			return
		}

		driver, err := h.driverQueries.GetDriverById(ctx, driver_queries.GetDriverByIdParams{
			RequestedManagerID: pgUserID,
			RequestedDriverID:  driverID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if driver == nil {
			http.Error(w, "driver not found", http.StatusNotFound)
			return
		}

		_, err = w.Write(driver)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// GetManagerDrivers -
func (h *Handlers) GetManagerDrivers() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := auth.FromContext(ctx).UserID()

		var pgUserID pgtype.Int8
		err := pgUserID.Scan(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		drivers, err := h.driverQueries.GetDriversRaw(ctx, pgUserID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, err = w.Write(drivers)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
