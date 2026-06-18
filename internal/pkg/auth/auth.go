package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"autopark/internal/config"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5/pgtype"
)

// TODO: про либу https://github.com/coreos/go-oidc/
// TODO: ручка для авторизации пользователя (вероятно туда будет редирект), /user/
// TODO: Storage в отдельный repository слой - сменить UI на pg независимый

// Storage -
type Storage interface {
	GetUserIDByKeycloakID(ctx context.Context, requestedID pgtype.UUID) (int64, error)
}

// Verifier -
type Verifier interface {
	Verify(ctx context.Context, rawIDToken string) (*oidc.IDToken, error)
}

// Auth -
type Auth struct {
	verifier Verifier
	storage  Storage
}

// NewAuth -
func NewAuth(
	ctx context.Context,
	authConfig config.AuthConfig,
	storage Storage,
) (*Auth, error) {
	issuer := fmt.Sprintf("http://%s:%d/realms/%s", authConfig.Host, authConfig.Port, authConfig.Realm)
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: authConfig.ClientID,
	})

	return &Auth{
		verifier: verifier,
		storage:  storage,
	}, nil
}

func (a *Auth) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
				return
			}

			rawToken := strings.TrimPrefix(header, "Bearer ")
			token, err := a.verifier.Verify(r.Context(), rawToken)

			if err != nil {
				http.Error(w, "failed verify token", http.StatusForbidden)
				return
			}

			var claims struct {
				Subject           string `json:"sub"`
				PreferredUsername string `json:"preferred_username"`
				Email             string `json:"email"`
			}

			if err = token.Claims(&claims); err != nil {
				http.Error(w, "invalid claims", http.StatusForbidden)
				return
			}

			var pgUUID pgtype.UUID
			err = pgUUID.Scan(claims.Subject)
			if err != nil {
				http.Error(w, "invalid subject", http.StatusBadRequest)
				return
			}

			userID, err := a.storage.GetUserIDByKeycloakID(ctx, pgUUID)
			if err != nil {
				http.Error(w, "invalid user id", http.StatusForbidden)
				return
			}

			ctx = InjectToContext(r.Context(), NewAuthData(
				userID,
				claims.Subject,
				claims.PreferredUsername,
			))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
