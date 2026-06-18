package enterprise

import (
	"encoding/json"
	"fmt"
	"net/http"

	enterprise_queries "autopark/internal/gen/queries/enterprise"
	"autopark/internal/pkg/auth"

	"github.com/jackc/pgx/v5/pgtype"
)

// CreateEnterpriseRequest -
type CreateEnterpriseRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Website string `json:"website"`
}

// CreateEnterpriseResponse -
type CreateEnterpriseResponse struct {
	EnterpriseID int64 `json:"enterprise_id"`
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

		var req CreateEnterpriseRequest

		if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
			return
		}

		if len(req.Name) == 0 {
			http.Error(w, "name is required", http.StatusBadRequest)
			return
		}

		enterpriseID, err := h.enterpriseQueries.CreateEnterprise(ctx, enterprise_queries.CreateEnterpriseParams{
			RequestedManagerID: pgUserID,
			EnterpriseName:     req.Name,
			EnterpriseEmail:    req.Email,
			EnterpriseWebsite:  req.Website,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp := CreateEnterpriseResponse{
			EnterpriseID: enterpriseID.Int64,
		}

		w.WriteHeader(http.StatusCreated)
		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
