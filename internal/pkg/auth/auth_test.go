package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"autopark/internal/pkg/auth/mock_storage"
	"autopark/internal/pkg/auth/mock_verifier"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// buildToken - создает тестовый токен
func buildToken(ctx context.Context, jsonPayload []byte) (*oidc.IDToken, error) {
	header := `{"alg":"none","typ":"JWT"}`
	encHeader := base64.RawURLEncoding.EncodeToString([]byte(header))
	encPayload := base64.RawURLEncoding.EncodeToString(jsonPayload)
	rawJWT := encHeader + "." + encPayload + "."

	staticKeySet := &oidc.StaticKeySet{}
	verifier := oidc.NewVerifier("https://test", staticKeySet, &oidc.Config{
		SkipClientIDCheck:          true,
		SkipExpiryCheck:            true,
		SkipIssuerCheck:            true,
		InsecureSkipSignatureCheck: true,
	})

	return verifier.Verify(ctx, rawJWT)
}

func TestBuildToken(t *testing.T) {
	payload := `{"sub":"test"}`
	token, err := buildToken(context.Background(), []byte(payload))
	require.NoError(t, err)
	require.NotNil(t, token)

	var claims struct {
		Sub string `json:"sub"`
	}
	err = token.Claims(&claims)
	require.NoError(t, err)
	require.Equal(t, "test", claims.Sub)
}

func TestMiddleware(t *testing.T) {
	t.Parallel()

	successPayload := map[string]string{
		"sub":                "550e8400-e29b-41d4-a716-446655440000",
		"preferred_username": "testuser",
		"email":              "test@example.com",
	}

	type testCase struct {
		name       string
		authHeader string

		setupMocks func(v *mock_verifier.MockVerifier, s *mock_storage.MockStorage)

		expectedCode      int
		expectedBodyCheck func(t *testing.T, body string)
	}

	for _, tt := range []testCase{
		{
			name:         "no_auth_header",
			authHeader:   "",
			setupMocks:   func(v *mock_verifier.MockVerifier, s *mock_storage.MockStorage) {},
			expectedCode: http.StatusUnauthorized,
			expectedBodyCheck: func(t *testing.T, body string) {
				require.Contains(t, body, http.StatusText(http.StatusUnauthorized))
			},
		},
		{
			name:       "verify_token_error",
			authHeader: "Bearer invalidtoken",
			setupMocks: func(v *mock_verifier.MockVerifier, s *mock_storage.MockStorage) {
				v.EXPECT().
					Verify(gomock.Any(), "invalidtoken").
					Return(nil, errors.New("token verification failed")).
					Times(1)
			},
			expectedCode: http.StatusForbidden,
			expectedBodyCheck: func(t *testing.T, body string) {
				require.Contains(t, body, "failed verify token")
			},
		},
		{
			name:       "storage_error",
			authHeader: "Bearer validsubject",
			setupMocks: func(v *mock_verifier.MockVerifier, s *mock_storage.MockStorage) {
				jsonPayload, err := json.Marshal(successPayload)
				require.NoError(t, err)

				v.EXPECT().
					Verify(gomock.Any(), "validsubject").
					DoAndReturn(func(ctx context.Context, rawIDToken string) (*oidc.IDToken, error) {
						return buildToken(ctx, jsonPayload)
					}).
					Times(1)

				var expectedUUID pgtype.UUID
				err = expectedUUID.Scan("550e8400-e29b-41d4-a716-446655440000")
				require.NoError(t, err)

				s.EXPECT().
					GetUserIDByKeycloakID(gomock.Any(), expectedUUID).
					Return(int64(0), errors.New("user not found")).
					Times(1)
			},
			expectedCode: http.StatusForbidden,
			expectedBodyCheck: func(t *testing.T, body string) {
				require.Contains(t, body, "invalid user id")
			},
		},
		{
			name:       "success",
			authHeader: "Bearer validsubject",
			setupMocks: func(v *mock_verifier.MockVerifier, s *mock_storage.MockStorage) {
				jsonPayload, err := json.Marshal(successPayload)
				require.NoError(t, err)

				v.EXPECT().
					Verify(gomock.Any(), "validsubject").
					DoAndReturn(func(ctx context.Context, rawIDToken string) (*oidc.IDToken, error) {
						return buildToken(ctx, jsonPayload)
					}).
					Times(1)

				var expectedUUID pgtype.UUID
				err = expectedUUID.Scan("550e8400-e29b-41d4-a716-446655440000")
				require.NoError(t, err)

				s.EXPECT().
					GetUserIDByKeycloakID(gomock.Any(), expectedUUID).
					Return(int64(42), nil).
					Times(1)
			},
			expectedCode: http.StatusOK,
			expectedBodyCheck: func(t *testing.T, body string) {
				require.Contains(t, body, "hello from next handler")
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockV := mock_verifier.NewMockVerifier(ctrl)
			mockS := mock_storage.NewMockStorage(ctrl)

			if tt.setupMocks != nil {
				tt.setupMocks(mockV, mockS)
			}

			a := &Auth{
				verifier: mockV,
				storage:  mockS,
			}

			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				authData := FromContext(r.Context())
				require.NotNil(t, authData)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("hello from next handler"))
			})

			middleware := a.Middleware()
			handler := middleware(nextHandler)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			require.Equal(t, tt.expectedCode, rec.Code)

			if tt.expectedBodyCheck != nil {
				tt.expectedBodyCheck(t, rec.Body.String())
			}
		})
	}
}
