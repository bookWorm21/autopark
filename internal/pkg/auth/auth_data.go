package auth

import "context"

type authDataCtxKey string

var (
	authDataCtxValue authDataCtxKey = "authData"
)

// AuthData -
type AuthData struct {
	userID        int64
	outsideAuthID string
	username      string
}

// NewAuthData -
func NewAuthData(
	userID int64,
	outsideAuthID string,
	username string,
) *AuthData {
	return &AuthData{
		userID:        userID,
		outsideAuthID: outsideAuthID,
		username:      username,
	}
}

// UserID -
func (ad *AuthData) UserID() int64 {
	return ad.userID
}

// OutsideAuthID -
func (ad *AuthData) OutsideAuthID() string {
	return ad.outsideAuthID
}

// Username -
func (ad *AuthData) Username() string {
	return ad.username
}

// InjectToContext -
func InjectToContext(ctx context.Context, authData *AuthData) context.Context {
	return context.WithValue(ctx, authDataCtxValue, authData)
}

// FromContext -
func FromContext(ctx context.Context) *AuthData {
	return ctx.Value(authDataCtxValue).(*AuthData)
}
