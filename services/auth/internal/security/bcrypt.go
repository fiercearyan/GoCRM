// Package security provides cryptographic adapters for the Auth service.
package security

import "golang.org/x/crypto/bcrypt"

// BcryptHasher implements service.PasswordHasher using bcrypt. Cost 12 balances
// security and latency for interactive logins.
type BcryptHasher struct {
	cost int
}

// NewBcryptHasher returns a hasher at the given cost (clamped to bcrypt limits).
func NewBcryptHasher(cost int) *BcryptHasher {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = 12
	}
	return &BcryptHasher{cost: cost}
}

// Hash returns the bcrypt hash of password.
func (h *BcryptHasher) Hash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Compare returns nil when password matches hash, an error otherwise.
func (h *BcryptHasher) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
