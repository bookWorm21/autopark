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

func TestUpdateByID(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name      string
		id        string
		request   UpdateVehicleRequest
		mockSetup func(m *mock_queries.MockQueries)

		expectedCode      int
		expectedBodyCheck func(t *testing.T, body *bytes.Buffer)
	}

	for _, tt := range []testCase{
		{
			name: "success",
			id:   "1",
			request: UpdateVehicleRequest{
				VehicleNumber: pgtype.Text{String: "B456CD", Valid: true},
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					UpdateVehicle(gomock.Any(), vehicle_queries.UpdateVehicleParams{
						VehicleNumber:      pgtype.Text{String: "B456CD", Valid: true},
						RequestedVehicleID: 1,
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
					}).
					Return(int64(1), nil).
					Times(1)
			},
			expectedCode: http.StatusOK,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				var resp UpdateVehicleResponse
				err := json.Unmarshal(body.Bytes(), &resp)
				require.NoError(t, err)
				require.Equal(t, int64(1), resp.VehicleID)
			},
		},
		{
			name: "not_found",
			id:   "999",
			request: UpdateVehicleRequest{
				VehicleNumber: pgtype.Text{String: "B456CD", Valid: true},
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					UpdateVehicle(gomock.Any(), vehicle_queries.UpdateVehicleParams{
						VehicleNumber:      pgtype.Text{String: "B456CD", Valid: true},
						RequestedVehicleID: 999,
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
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
			name: "db_error",
			id:   "1",
			request: UpdateVehicleRequest{
				VehicleNumber: pgtype.Text{String: "B456CD", Valid: true},
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					UpdateVehicle(gomock.Any(), vehicle_queries.UpdateVehicleParams{
						VehicleNumber:      pgtype.Text{String: "B456CD", Valid: true},
						RequestedVehicleID: 1,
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
		{
			name:    "invalid_id",
			id:      "abc",
			request: UpdateVehicleRequest{},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					UpdateVehicle(gomock.Any(), gomock.Any()).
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

			bodyBytes, err := json.Marshal(tt.request)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPut, "/", bytes.NewReader(bodyBytes))
			req = req.WithContext(auth.InjectToContext(req.Context(), authData))
			req.SetPathValue("id", tt.id)
			rec := httptest.NewRecorder()

			h.UpdateByID()(rec, req)

			require.Equal(t, tt.expectedCode, rec.Code)

			if tt.expectedBodyCheck != nil {
				tt.expectedBodyCheck(t, rec.Body)
			}
		})
	}
}
