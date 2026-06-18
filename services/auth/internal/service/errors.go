package service

import (
	"errors"

	"github.com/gocrm/pkg/apperror"
	"github.com/gocrm/services/auth/internal/domain"
)

// toAppError translates a domain or infrastructure error into a typed
// application error suitable for transport. Unknown errors become INTERNAL,
// which the handler renders as a 500 without leaking the cause.
func toAppError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials), errors.Is(err, domain.ErrUserInactive):
		// Deliberately identical message to avoid user enumeration.
		return apperror.New(apperror.CodeInvalidCreds, "Email or password is incorrect")
	case errors.Is(err, domain.ErrOrganizationNotFound):
		return apperror.New(apperror.CodeNotFound, "Organization not found")
	case errors.Is(err, domain.ErrUserNotFound):
		return apperror.New(apperror.CodeNotFound, "User not found")
	case errors.Is(err, domain.ErrRoleNotFound):
		return apperror.New(apperror.CodeNotFound, "Role not found")
	case errors.Is(err, domain.ErrEmailTaken):
		return apperror.New(apperror.CodeConflict, "A user with this email already exists")
	case errors.Is(err, domain.ErrWeakPassword):
		return apperror.New(apperror.CodeValidation, err.Error())
	case errors.Is(err, domain.ErrRefreshExpired):
		return apperror.New(apperror.CodeTokenExpired, "Refresh token has expired")
	case errors.Is(err, domain.ErrRefreshRevoked), errors.Is(err, domain.ErrRefreshNotFound):
		return apperror.New(apperror.CodeTokenRevoked, "Refresh token is no longer valid")
	default:
		var ae *apperror.Error
		if errors.As(err, &ae) {
			return ae
		}
		return apperror.Wrap(apperror.CodeInternal, "An unexpected error occurred", err)
	}
}
