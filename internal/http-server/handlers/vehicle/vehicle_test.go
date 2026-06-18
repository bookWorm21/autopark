package vehicle

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"autopark/internal/http-server/handlers/vehicle/mock_queries"
	"autopark/internal/pkg/auth"

	vehicle_queries "autopark/internal/gen/queries/vehicle"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestDeleteByID(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name      string
		id        string
		mockSetup func(m *mock_queries.MockQueries)

		expectedCode      int
		expectedBodyCheck func(t *testing.T, body *bytes.Buffer)
	}

	for _, tt := range []testCase{
		{
			name: "success",
			id:   "42",
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					DeleteVehicle(gomock.Any(), vehicle_queries.DeleteVehicleParams{
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
						RequestedVehicleID: 42,
					}).
					Return(int64(42), nil).
					Times(1)
			},
			expectedCode: http.StatusNoContent,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Empty(t, body.String())
			},
		},
		{
			name: "not_found",
			id:   "42",
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					DeleteVehicle(gomock.Any(), vehicle_queries.DeleteVehicleParams{
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
						RequestedVehicleID: 42,
					}).
					Return(int64(0), nil).
					Times(1)
			},
			expectedCode: http.StatusNotFound,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Contains(t, body.String(), "vehicle not found")
			},
		},
		{
			name: "has_existing_dependencies",
			id:   "42",
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					DeleteVehicle(gomock.Any(), vehicle_queries.DeleteVehicleParams{
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
						RequestedVehicleID: 42,
					}).
					Return(int64(0), &pgconn.PgError{Code: pgerrcode.ForeignKeyViolation}).
					Times(1)
			},
			expectedCode: http.StatusConflict,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Contains(t, body.String(), "vehicle has existing dependencies")
			},
		},
		{
			name: "db_error",
			id:   "42",
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					DeleteVehicle(gomock.Any(), vehicle_queries.DeleteVehicleParams{
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
						RequestedVehicleID: 42,
					}).
					Return(int64(0), errors.New("db error")).
					Times(1)
			},
			expectedCode: http.StatusInternalServerError,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Contains(t, body.String(), "db error")
			},
		},
		{
			name: "invalid_id",
			id:   "abc",
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					DeleteVehicle(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectedCode: http.StatusBadRequest,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Contains(t, body.String(), "invalid id")
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockQueries := mock_queries.NewMockQueries(ctrl)

			if tt.mockSetup != nil {
				tt.mockSetup(mockQueries)
			}

			h := MakeHandlers(mockQueries)

			authData := auth.FakerAuthData{
				UserID: 100500,
			}.Fake(t)

			req := httptest.NewRequest(http.MethodDelete, "/", nil)
			req = req.WithContext(auth.InjectToContext(req.Context(), authData))
			req.SetPathValue("id", tt.id)
			rec := httptest.NewRecorder()

			h.DeleteByID()(rec, req)

			require.Equal(t, tt.expectedCode, rec.Code)

			if tt.expectedBodyCheck != nil {
				tt.expectedBodyCheck(t, rec.Body)
			}
		})
	}
}
