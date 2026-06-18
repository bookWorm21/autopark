package enterprise

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	enterprise_queries "autopark/internal/gen/queries/enterprise"
	"autopark/internal/pkg/auth"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// Handlers -
type Handlers struct {
	enterpriseQueries Queries
}

// MakeHandlers -
func MakeHandlers(
	queries Queries,
) *Handlers {
	return &Handlers{
		enterpriseQueries: queries,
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

		enterpriseIDParam := r.PathValue("id")

		enterpriseID, err := strconv.ParseInt(enterpriseIDParam, 10, 64)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid id %s", enterpriseIDParam), http.StatusBadRequest)
			return
		}

		enterprise, err := h.enterpriseQueries.GetEnterpriseById(ctx, enterprise_queries.GetEnterpriseByIdParams{
			RequestedManagerID:    pgUserID,
			RequestedEnterpriseID: enterpriseID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if enterprise == nil {
			http.Error(w, "enterprise not found", http.StatusNotFound)
			return
		}

		_, err = w.Write(enterprise)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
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

		enterpriseIDParam := r.PathValue("id")

		enterpriseID, err := strconv.ParseInt(enterpriseIDParam, 10, 64)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid id %s", enterpriseIDParam), http.StatusBadRequest)
			return
		}

		var pgEnterpriseID pgtype.Int8
		err = pgEnterpriseID.Scan(enterpriseID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		deletedID, err := h.enterpriseQueries.DeleteEnterprise(ctx, enterprise_queries.DeleteEnterpriseParams{
			RequestedManagerID:    pgUserID,
			RequestedEnterpriseID: pgEnterpriseID,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
				http.Error(w, "enterprise has existing dependencies", http.StatusConflict)
				return
			}

			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if deletedID == 0 {
			http.Error(w, "enterprise not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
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

		enterprises, err := h.enterpriseQueries.GetEnterprisesRaw(ctx, pgUserID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, err = w.Write(enterprises)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
