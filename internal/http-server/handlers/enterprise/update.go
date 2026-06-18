package enterprise

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	enterprise_queries "autopark/internal/gen/queries/enterprise"
	"autopark/internal/pkg/auth"

	"github.com/jackc/pgx/v5/pgtype"
)

// UpdateEnterpriseRequest -
type UpdateEnterpriseRequest struct {
	EnterpriseName    pgtype.Text `json:"name"`
	EnterpriseEmail   pgtype.Text `json:"email"`
	EnterpriseWebsite pgtype.Text `json:"website"`
}

// UpdateEnterpriseResponse -
type UpdateEnterpriseResponse struct {
	EnterpriseID int64 `json:"enterprise_id"`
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

		enterpriseIDParam := r.PathValue("id")

		enterpriseID, err := strconv.ParseInt(enterpriseIDParam, 10, 64)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid id %s", enterpriseIDParam), http.StatusBadRequest)
			return
		}

		var req UpdateEnterpriseRequest
		if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
			return
		}

		updatedID, err := h.enterpriseQueries.UpdateEnterprise(ctx, enterprise_queries.UpdateEnterpriseParams{
			RequestedManagerID:    pgUserID,
			RequestedEnterpriseID: enterpriseID,
			EnterpriseName:        req.EnterpriseName,
			EnterpriseEmail:       req.EnterpriseEmail,
			EnterpriseWebsite:     req.EnterpriseWebsite,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if updatedID == 0 {
			http.Error(w, "enterprise not found", http.StatusNotFound)
			return
		}

		resp := UpdateEnterpriseResponse{
			EnterpriseID: updatedID,
		}

		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
