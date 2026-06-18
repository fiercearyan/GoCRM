package domain

import "time"

// RefreshToken is a long-lived, opaque credential used to obtain new access
// tokens. Only its SHA-256 hash is ever persisted; the plaintext is shown to
// the client exactly once.
type RefreshToken struct {
	ID             string
	UserID         string
	OrganizationID string
	TokenHash      string
	UserAgent      string
	IPAddress      string
	ExpiresAt      time.Time
	RevokedAt      *time.Time
	CreatedAt      time.Time
}

// IsRevoked reports whether the token has been explicitly revoked.
func (t *RefreshToken) IsRevoked() bool { return t.RevokedAt != nil }

// IsExpired reports whether the token has passed its expiry as of now.
func (t *RefreshToken) IsExpired(now time.Time) bool { return now.After(t.ExpiresAt) }

// IsUsable reports whether the token may be exchanged for new tokens.
func (t *RefreshToken) IsUsable(now time.Time) bool {
	return !t.IsRevoked() && !t.IsExpired(now)
}
