package enterprise

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"autopark/internal/http-server/handlers/enterprise/mock_queries"
	"autopark/internal/pkg/auth"

	enterprise_queries "autopark/internal/gen/queries/enterprise"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name      string
		request   CreateEnterpriseRequest
		mockSetup func(m *mock_queries.MockQueries)

		expectedCode      int
		expectedBodyCheck func(t *testing.T, body *bytes.Buffer)
	}

	for _, tt := range []testCase{
		{
			name: "success",
			request: CreateEnterpriseRequest{
				Name:    "Test Enterprise",
				Email:   "test@example.com",
				Website: "https://test.example.com",
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				enterpriseID := pgtype.Int8{Int64: 42, Valid: true}
				m.EXPECT().
					CreateEnterprise(gomock.Any(), enterprise_queries.CreateEnterpriseParams{
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
						EnterpriseName:     "Test Enterprise",
						EnterpriseEmail:    "test@example.com",
						EnterpriseWebsite:  "https://test.example.com",
					}).
					Return(enterpriseID, nil).
					Times(1)
			},
			expectedCode: http.StatusCreated,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				var resp CreateEnterpriseResponse
				err := json.Unmarshal(body.Bytes(), &resp)
				require.NoError(t, err)
				require.Equal(t, int64(42), resp.EnterpriseID)
			},
		},
		{
			name:    "invalid_request_name_required",
			request: CreateEnterpriseRequest{},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					CreateEnterprise(gomock.Any(), gomock.Any()).
					Times(0)
			},
			expectedCode: http.StatusBadRequest,
			expectedBodyCheck: func(t *testing.T, body *bytes.Buffer) {
				require.Contains(t, body.String(), "name is required")
			},
		},
		{
			name: "db_error",
			request: CreateEnterpriseRequest{
				Name:    "Test Enterprise",
				Email:   "test@example.com",
				Website: "https://test.example.com",
			},
			mockSetup: func(m *mock_queries.MockQueries) {
				m.EXPECT().
					CreateEnterprise(gomock.Any(), enterprise_queries.CreateEnterpriseParams{
						RequestedManagerID: pgtype.Int8{Int64: 100500, Valid: true},
						EnterpriseName:     "Test Enterprise",
						EnterpriseEmail:    "test@example.com",
						EnterpriseWebsite:  "https://test.example.com",
					}).
					Return(pgtype.Int8{}, errors.New("db error")).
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
