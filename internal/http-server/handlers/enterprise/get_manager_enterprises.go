package enterprise

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	enterprise_queries "autopark/internal/gen/queries/enterprise"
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

// EnterprisesCursorResponse - ответ со списком предприятий и курсором для следующей страницы.
type EnterprisesCursorResponse struct {
	Enterprises json.RawMessage `json:"enterprises"`
	NextCursor  string          `json:"next_cursor"`
}

// EnterpriseJSON - структура для анмаршаллинга одного предприятия из ответа БД.
type EnterpriseJSON struct {
	EnterpriseID int64   `json:"enterprise_id"`
	Name         string  `json:"name"`
	Email        *string `json:"email"`
	Website      *string `json:"website"`
	Drivers      []int64 `json:"drivers"`
	Vehicles     []int64 `json:"vehicles"`
}

// GetManagerEnterprises -
func (h *Handlers) GetManagerEnterprises() func(http.ResponseWriter, *http.Request) {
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

		enterpriseRowsList, err := h.enterpriseQueries.GetEnterprisesRawCursor(ctx, enterprise_queries.GetEnterprisesRawCursorParams{
			RequestedManagerID: pgUserID,
			CursorLastSeenID:   cur.LastSeenID(),
			CursorLimit:        cur.Limit(),
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		allEnterprisesBytes := jsonutil.CollectRawJSONRows(enterpriseRowsList)

		nextCursor := ""
		var enterprises []EnterpriseJSON
		if err = json.Unmarshal(allEnterprisesBytes, &enterprises); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		nextCursor, err = buildNextCursor(cur, enterprises)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp := EnterprisesCursorResponse{
			Enterprises: allEnterprisesBytes,
			NextCursor:  nextCursor,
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
	enterprises []EnterpriseJSON,
) (string, error) {
	if len(enterprises) == 0 {
		return "", nil
	}
	lastEnterpriseID := enterprises[len(enterprises)-1].EnterpriseID
	if lastEnterpriseID == 0 {
		return "", nil
	}

	nextCursorRaw := CursorResponse{
		LastSeenID: lastEnterpriseID,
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
