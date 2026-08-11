package vehicle

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	vehicle_queries "autopark/internal/gen/queries/vehicle"
	"autopark/internal/pkg/auth"
	"autopark/internal/pkg/domain/cursor"
	jsonutil "autopark/internal/pkg/json"

	"github.com/jackc/pgx/v5/pgtype"
)

// DefaultLimit - лимит записей на странице по умолчанию.
const DefaultLimit int32 = 10

// MaxLimit -
const MaxLimit int32 = 100

// CursorResponse - структура курсора, приходящая от клиента в виде JSON (в base64).
type CursorResponse struct {
	LastSeenID int64 `json:"last_seen_id"`
	Limit      int32 `json:"limit"`
}

// VehiclesCursorResponse - ответ со списком автомобилей и курсором для следующей страницы.
type VehiclesCursorResponse struct {
	Vehicles   json.RawMessage `json:"vehicles"`
	NextCursor string          `json:"next_cursor"`
}

// VehicleJSON - структура для анмаршаллинга одного автомобиля из ответа БД.
type VehicleJSON struct {
	VehicleID       int64   `json:"vehicle_id"`
	EnterpriseID    *int64  `json:"enterprise_id"`
	VehicleNumber   string  `json:"vehicle_number"`
	ModelID         int64   `json:"model_id"`
	ManufactureYear int32   `json:"manufacture_year"`
	CountryOfOrigin string  `json:"country_of_origin"`
	Mileage         int32   `json:"mileage"`
	PriceAmount     *int64  `json:"price_amount"`
	PriceCurrency   *string `json:"price_currency"`
}

// GetManagerVehicles -
func (h *Handlers) GetManagerVehicles() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := auth.FromContext(ctx).UserID()

		var pgUserID pgtype.Int8
		err := pgUserID.Scan(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		limit := DefaultLimit
		if limitParam := r.URL.Query().Get(QueryParamLimit); len(limitParam) > 0 {
			var parsedLimit int64
			parsedLimit, err = strconv.ParseInt(limitParam, 10, 32)
			if err != nil || parsedLimit <= 0 {
				http.Error(w, fmt.Sprintf("invalid %s: %s", QueryParamLimit, limitParam), http.StatusBadRequest)
				return
			}
			limit = int32(parsedLimit)
		}

		if limit > MaxLimit {
			http.Error(w, fmt.Sprintf("invalid %s: %d, max value is %d", QueryParamLimit, limit, MaxLimit), http.StatusBadRequest)
			return
		}

		cur := cursor.Make(0, limit)
		if cursorParam := r.URL.Query().Get(QueryParamCursor); len(cursorParam) > 0 {
			var decoded []byte
			decoded, err = base64.StdEncoding.DecodeString(cursorParam)
			if err != nil {
				http.Error(w, fmt.Sprintf("invalid %s: %v", QueryParamCursor, err), http.StatusBadRequest)
				return
			}

			var cr CursorResponse
			if err = json.Unmarshal(decoded, &cr); err != nil {
				http.Error(w, fmt.Sprintf("invalid %s: %v", QueryParamCursor, err), http.StatusBadRequest)
				return
			}
			if limit == 0 {
				limit = cr.Limit
			}
			cur = cursor.Make(cr.LastSeenID, limit)
		}

		vehicleRowsList, err := h.vehicleQueries.GetVehiclesRawCursor(ctx, vehicle_queries.GetVehiclesRawCursorParams{
			RequestedManagerID: pgUserID,
			CursorLastSeenID:   cur.LastSeenID(),
			CursorLimit:        cur.Limit(),
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		allVehiclesBytes := jsonutil.CollectRawJSONRows(vehicleRowsList)

		nextCursor := ""
		var vehicles []VehicleJSON
		if err = json.Unmarshal(allVehiclesBytes, &vehicles); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		nextCursor, err = buildNextCursor(cur, vehicles)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp := VehiclesCursorResponse{
			Vehicles:   allVehiclesBytes,
			NextCursor: nextCursor,
		}

		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func buildNextCursor(
	prevCur cursor.Cursor,
	vehicles []VehicleJSON,
) (string, error) {
	if len(vehicles) == 0 {
		return "", nil
	}
	lastVehicleID := vehicles[len(vehicles)-1].VehicleID
	if lastVehicleID == 0 {
		return "", nil
	}

	nextCursorRaw := CursorResponse{
		LastSeenID: lastVehicleID,
		Limit:      prevCur.Limit(),
	}
	var nextCursorBytes []byte
	nextCursorBytes, err := json.Marshal(nextCursorRaw)
	if err != nil {
		return "", err
	}
	nextCursor := base64.StdEncoding.EncodeToString(nextCursorBytes)
	return nextCursor, nil
}
