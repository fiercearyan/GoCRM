package domain

import (
	"strings"
	"time"
	"unicode"
)

// UserStatus enumerates the lifecycle states of a user.
type UserStatus string

const (
	StatusActive   UserStatus = "active"
	StatusInvited  UserStatus = "invited"
	StatusDisabled UserStatus = "disabled"
)

// Valid reports whether s is a known status.
func (s UserStatus) Valid() bool {
	switch s {
	case StatusActive, StatusInvited, StatusDisabled:
		return true
	default:
		return false
	}
}

// User is a member of an organization. PasswordHash is never serialized to
// JSON (the `-` tag) so it cannot leak through an API response.
type User struct {
	ID             string
	OrganizationID string
	Email          string
	PasswordHash   string `json:"-"`
	FirstName      string
	LastName       string
	Status         UserStatus
	LastLoginAt    *time.Time
	Audit

	// Roles and Permissions are populated on read; they are not stored on the
	// users table directly.
	Roles       []string
	Permissions []string
}

// FullName returns the user's display name.
func (u *User) FullName() string {
	return strings.TrimSpace(u.FirstName + " " + u.LastName)
}

// IsActive reports whether the user may authenticate.
func (u *User) IsActive() bool { return u.Status == StatusActive && u.DeletedAt == nil }

// NormalizeEmail lowercases and trims an email for consistent storage/lookup.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidatePassword enforces the minimum password policy: at least 8 characters
// including a letter and a digit. Returns ErrWeakPassword when not satisfied.
func ValidatePassword(pw string) error {
	if len(pw) < 8 {
		return ErrWeakPassword
	}
	var hasLetter, hasDigit bool
	for _, r := range pw {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}
