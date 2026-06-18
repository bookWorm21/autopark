package vehicle

import (
	"encoding/json"
	"fmt"
	"net/http"

	vehicle_queries "autopark/internal/gen/queries/vehicle"
	"autopark/internal/pkg/auth"

	"github.com/jackc/pgx/v5/pgtype"
)

// CreateVehicleRequest -
type CreateVehicleRequest struct {
	VehicleNumber   string `json:"vehicle_number"`
	CountryOfOrigin string `json:"country_of_origin"`
	Mileage         int32  `json:"mileage"`
	ManufactureYear int16  `json:"manufacture_year"`
	PriceAmount     int64  `json:"price_amount"`
	PriceCurrency   string `json:"price_currency"`
	ModelID         int64  `json:"model_id"`
	EnterpriseID    int64  `json:"enterprise_id"`
}

// CreateVehicleResponse -
type CreateVehicleResponse struct {
	VehicleID int64 `json:"vehicle_id"`
}

func (h *Handlers) Create() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userID := auth.FromContext(r.Context()).UserID()

		var pgUserID pgtype.Int8
		err := pgUserID.Scan(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var req CreateVehicleRequest

		if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
			return
		}

		var pgModelID pgtype.Int8
		if err = pgModelID.Scan(req.ModelID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var pgEnterpriseID pgtype.Int8
		if err = pgEnterpriseID.Scan(req.EnterpriseID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		vehicleID, err := h.vehicleQueries.CreateVehicle(ctx, vehicle_queries.CreateVehicleParams{
			VehicleNumber:      req.VehicleNumber,
			CountryOfOrigin:    req.CountryOfOrigin,
			Mileage:            req.Mileage,
			ManufactureYear:    req.ManufactureYear,
			PriceAmount:        req.PriceAmount,
			PriceCurrency:      req.PriceCurrency,
			ModelID:            pgModelID,
			EnterpriseID:       pgEnterpriseID,
			RequestedManagerID: pgUserID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if vehicleID == 0 {
			http.Error(w, "enterprise not found or access denied", http.StatusForbidden)
			return
		}

		resp := CreateVehicleResponse{
			VehicleID: vehicleID,
		}

		w.WriteHeader(http.StatusCreated)
		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
