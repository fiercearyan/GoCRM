// Package jwt issues and verifies short-lived access tokens. Refresh tokens are
// opaque random values handled by the auth service (stored hashed); this
// package is concerned only with the signed access JWT.
package jwt

import (
	"errors"
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Common verification errors.
var (
	ErrExpired = errors.New("jwt: token expired")
	ErrInvalid = errors.New("jwt: token invalid")
)

// Claims is the GoCRM access-token claim set.
type Claims struct {
	gojwt.RegisteredClaims
	OrganizationID string   `json:"org"`
	Roles          []string `json:"roles,omitempty"`
	Permissions    []string `json:"perms,omitempty"`
}

// Manager signs and verifies access tokens using HMAC (HS256).
// The signing key is injected from configuration — never hardcoded.
type Manager struct {
	signingKey []byte
	issuer     string
	accessTTL  time.Duration
}

// NewManager constructs a Manager. signingKey must be non-empty.
func NewManager(signingKey, issuer string, accessTTL time.Duration) (*Manager, error) {
	if signingKey == "" {
		return nil, errors.New("jwt: signing key must not be empty")
	}
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}
	return &Manager{signingKey: []byte(signingKey), issuer: issuer, accessTTL: accessTTL}, nil
}

// AccessTTL exposes the configured access-token lifetime.
func (m *Manager) AccessTTL() time.Duration { return m.accessTTL }

// GenerateAccessToken signs an access token. It returns the token string and
// its unique jti so the caller can track/revoke it.
func (m *Manager) GenerateAccessToken(userID, orgID string, roles, perms []string, now time.Time) (token, jti string, err error) {
	jti = uuid.NewString()
	claims := Claims{
		RegisteredClaims: gojwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    m.issuer,
			ID:        jti,
			IssuedAt:  gojwt.NewNumericDate(now),
			NotBefore: gojwt.NewNumericDate(now),
			ExpiresAt: gojwt.NewNumericDate(now.Add(m.accessTTL)),
		},
		OrganizationID: orgID,
		Roles:          roles,
		Permissions:    perms,
	}
	t := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(m.signingKey)
	if err != nil {
		return "", "", fmt.Errorf("jwt: sign: %w", err)
	}
	return signed, jti, nil
}

// Parse validates a token's signature and standard claims and returns the
// parsed claims. Expired tokens return ErrExpired; all other failures ErrInvalid.
func (m *Manager) Parse(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	_, err := gojwt.ParseWithClaims(tokenStr, claims, func(t *gojwt.Token) (any, error) {
		if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("jwt: unexpected signing method %v", t.Header["alg"])
		}
		return m.signingKey, nil
	}, gojwt.WithIssuer(m.issuer), gojwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		if errors.Is(err, gojwt.ErrTokenExpired) {
			return nil, ErrExpired
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return claims, nil
}
