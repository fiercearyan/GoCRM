// Package dto defines request/response shapes and their validation rules for
// the Auth service HTTP API. DTOs are mapped to/from domain types in handlers
// so the domain never depends on transport concerns.
package dto

import (
	"time"

	"github.com/gocrm/services/auth/internal/domain"
)

// --- Requests ---

// RegisterRequest creates an organization and its owner.
type RegisterRequest struct {
	OrganizationName string `json:"organization_name" binding:"required,min=2,max=120"`
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password" binding:"required,min=8,max=128"`
	FirstName        string `json:"first_name" binding:"required,max=80"`
	LastName         string `json:"last_name" binding:"required,max=80"`
}

// LoginRequest authenticates a user within an organization.
type LoginRequest struct {
	OrganizationSlug string `json:"organization_slug" binding:"required"`
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password" binding:"required"`
}

// RefreshRequest exchanges a refresh token for a new pair.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// LogoutRequest revokes a refresh token.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// InviteUserRequest creates a new user in the caller's organization.
type InviteUserRequest struct {
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=8,max=128"`
	FirstName string `json:"first_name" binding:"required,max=80"`
	LastName  string `json:"last_name" binding:"required,max=80"`
}

// UpdateUserRequest applies partial profile/status updates.
type UpdateUserRequest struct {
	FirstName *string `json:"first_name" binding:"omitempty,max=80"`
	LastName  *string `json:"last_name" binding:"omitempty,max=80"`
	Status    *string `json:"status" binding:"omitempty,oneof=active invited disabled"`
}

// AssignRoleRequest grants a role to a user.
type AssignRoleRequest struct {
	RoleID string `json:"role_id" binding:"required,uuid"`
}

// --- Responses ---

// UserResponse is the public projection of a user — never includes secrets.
type UserResponse struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	Email          string     `json:"email"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	FullName       string     `json:"full_name"`
	Status         string     `json:"status"`
	Roles          []string   `json:"roles,omitempty"`
	Permissions    []string   `json:"permissions,omitempty"`
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// TokenResponse carries issued credentials.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// AuthResponse is returned by register/login/refresh.
type AuthResponse struct {
	User   UserResponse  `json:"user"`
	Tokens TokenResponse `json:"tokens"`
}

// RoleResponse is the public projection of a role.
type RoleResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsSystem    bool   `json:"is_system"`
}

// --- Mappers ---

// NewUserResponse projects a domain user (dropping the password hash).
func NewUserResponse(u *domain.User) UserResponse {
	return UserResponse{
		ID:             u.ID,
		OrganizationID: u.OrganizationID,
		Email:          u.Email,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		FullName:       u.FullName(),
		Status:         string(u.Status),
		Roles:          u.Roles,
		Permissions:    u.Permissions,
		LastLoginAt:    u.LastLoginAt,
		CreatedAt:      u.CreatedAt,
	}
}

// NewRoleResponse projects a domain role.
func NewRoleResponse(r domain.Role) RoleResponse {
	return RoleResponse{ID: r.ID, Name: r.Name, Description: r.Description, IsSystem: r.IsSystem}
}
