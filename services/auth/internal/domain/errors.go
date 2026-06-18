package domain

import "errors"

// Domain sentinel errors. The service layer translates these into typed
// application errors (pkg/apperror) for transport. Keeping them here lets the
// domain remain free of transport concerns while still expressing intent.
var (
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrUserNotFound         = errors.New("user not found")
	ErrRoleNotFound         = errors.New("role not found")
	ErrEmailTaken           = errors.New("email already in use")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrUserInactive         = errors.New("user is not active")
	ErrWeakPassword         = errors.New("password must be at least 8 characters and include a letter and a digit")
	ErrRefreshNotFound      = errors.New("refresh token not found")
	ErrRefreshRevoked       = errors.New("refresh token has been revoked")
	ErrRefreshExpired       = errors.New("refresh token has expired")
)
