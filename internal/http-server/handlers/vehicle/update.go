package vehicle

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	vehicle_queries "autopark/internal/gen/queries/vehicle"
	"autopark/internal/pkg/auth"

	"github.com/jackc/pgx/v5/pgtype"
)

// UpdateVehicleRequest -
type UpdateVehicleRequest struct {
	VehicleNumber   pgtype.Text `json:"vehicle_number"`
	CountryOfOrigin pgtype.Text `json:"country_of_origin"`
	Mileage         pgtype.Int4 `json:"mileage"`
	ManufactureYear pgtype.Int2 `json:"manufacture_year"`
	PriceAmount     pgtype.Int8 `json:"price_amount"`
	PriceCurrency   pgtype.Text `json:"price_currency"`
	ModelID         pgtype.Int8 `json:"model_id"`
	EnterpriseID    pgtype.Int8 `json:"enterprise_id"`
}

// UpdateVehicleResponse -
type UpdateVehicleResponse struct {
	VehicleID int64 `json:"vehicle_id"`
}

// UpdateByID -
func (h *Handlers) UpdateByID() func(http.ResponseWriter, *http.Request) {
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

		var req UpdateVehicleRequest
		if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
			return
		}

		updatedID, err := h.vehicleQueries.UpdateVehicle(ctx, vehicle_queries.UpdateVehicleParams{
			RequestedManagerID: pgUserID,
			RequestedVehicleID: vehicleID,
			VehicleNumber:      req.VehicleNumber,
			CountryOfOrigin:    req.CountryOfOrigin,
			Mileage:            req.Mileage,
			ManufactureYear:    req.ManufactureYear,
			PriceAmount:        req.PriceAmount,
			PriceCurrency:      req.PriceCurrency,
			ModelID:            req.ModelID,
			EnterpriseID:       req.EnterpriseID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if updatedID == 0 {
			http.Error(w, "vehicle not found", http.StatusNotFound)
			return
		}

		resp := UpdateVehicleResponse{
			VehicleID: updatedID,
		}

		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
