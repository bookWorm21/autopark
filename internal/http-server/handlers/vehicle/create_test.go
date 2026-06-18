package vehicle

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"autopark/internal/http-server/handlers/vehicle/mock_queries"
	"autopark/internal/pkg/auth"

	vehicle_queries "autopark/internal/gen/queries/vehicle"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name      string
		request   CreateVehicleRequest
		mockSetup func(m *mock_queries.MockQueries)

		expectedCode      int
		expectedBodyCheck func(t *testing.T, body *bytes.Buffer)
	}

	for _, tt := range []testCase{
		{
			name: "success",
			request: CreateVehicleRequest{
				VehicleNumber: "A123BC",
				ModelID:       10,
				EnterpriseID:  20,
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					CreateVehicle(gomock.Any(), vehicle_queries.CreateVehicleParams{
						VehicleNumber:      "A123BC",
						ModelID:            pgtype.Int8{Int64: 10, Valid: true},
						EnterpriseID:       pgtype.Int8{Int64: 20, Valid: true},
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
					}).
					Return(int64(1), nil).
					Times(1)
			},
			expectedCode: http.StatusCreated,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				var resp CreateVehicleResponse
				err := json.Unmarshal(body.Bytes(), &resp)
				require.NoError(t, err)
				require.Equal(t, int64(1), resp.VehicleID)
			},
		},
		{
			name: "enterprise_not_found_or_access_denied",
			request: CreateVehicleRequest{
				VehicleNumber: "A123BC",
				ModelID:       10,
				EnterpriseID:  999,
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					CreateVehicle(gomock.Any(), vehicle_queries.CreateVehicleParams{
						VehicleNumber:      "A123BC",
						ModelID:            pgtype.Int8{Int64: 10, Valid: true},
						EnterpriseID:       pgtype.Int8{Int64: 999, Valid: true},
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
					}).
					Return(int64(0), nil).
					Times(1)
			},
			expectedCode: http.StatusForbidden,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Contains(t, body.String(), "enterprise not found or access denied")
			},
		},
		{
			name: "db_error",
			request: CreateVehicleRequest{
				VehicleNumber: "A123BC",
				ModelID:       10,
				EnterpriseID:  20,
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					CreateVehicle(gomock.Any(), vehicle_queries.CreateVehicleParams{
						VehicleNumber:      "A123BC",
						ModelID:            pgtype.Int8{Int64: 10, Valid: true},
						EnterpriseID:       pgtype.Int8{Int64: 20, Valid: true},
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
					}).
					Return(int64(0), errors.New("db error")).
					Times(1)
			},
			expectedCode: http.StatusInternalServerError,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Contains(t, body.String(), "db error")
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

			bodyBytes, err := json.Marshal(tt.request)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(bodyBytes))
			req = req.WithContext(auth.InjectToContext(req.Context(), authData))
			rec := httptest.NewRecorder()

			h.Create()(rec, req)

			require.Equal(t, tt.expectedCode, rec.Code)

			if tt.expectedBodyCheck != nil {
				tt.expectedBodyCheck(t, rec.Body)
			}
		})
	}
}
