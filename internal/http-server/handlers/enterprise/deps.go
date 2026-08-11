package enterprise

import (
	"context"

	enterprise_queries "autopark/internal/gen/queries/enterprise"

	"github.com/jackc/pgx/v5/pgtype"
)

// QueryParamCursor - имя query-параметра для курсора.
const QueryParamCursor = "cursor"

// QueryParamLimit - имя query-параметра для лимита.
const QueryParamLimit = "limit"

// Queries -
type Queries interface {
	CreateEnterprise(ctx context.Context, arg enterprise_queries.CreateEnterpriseParams) (pgtype.Int8, error)
	DeleteEnterprise(ctx context.Context, arg enterprise_queries.DeleteEnterpriseParams) (int64, error)
	GetEnterpriseById(ctx context.Context, arg enterprise_queries.GetEnterpriseByIdParams) ([]byte, error)
	GetEnterprisesRaw(ctx context.Context, requestedManagerID pgtype.Int8) ([]byte, error)
	GetEnterprisesRawCursor(ctx context.Context, arg enterprise_queries.GetEnterprisesRawCursorParams) ([][]byte, error)
	UpdateEnterprise(ctx context.Context, arg enterprise_queries.UpdateEnterpriseParams) (int64, error)
}
