package auth

import "testing"

// FakerAuthData -
type FakerAuthData struct {
	UserID        int64
	OutsideAuthID string
	Username      string
}

// Fake -
func (f FakerAuthData) Fake(t *testing.T) *AuthData {
	t.Helper()

	return &AuthData{
		userID:        f.UserID,
		outsideAuthID: f.OutsideAuthID,
		username:      f.Username,
	}
}
