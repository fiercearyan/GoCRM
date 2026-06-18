// Package handler contains the Gin HTTP adapters. Handlers bind and validate
// DTOs, invoke application services, and render the standard response envelope.
// They contain no business logic and never touch the database directly.
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/httpx"
	"github.com/gocrm/pkg/middleware"
	"github.com/gocrm/services/auth/internal/dto"
	"github.com/gocrm/services/auth/internal/service"
)

// AuthHandler serves authentication endpoints.
type AuthHandler struct {
	auth *service.AuthService
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Register handles POST /auth/register.
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, "Invalid registration payload", err.Error())
		return
	}
	res, err := h.auth.Register(c.Request.Context(), service.RegisterCommand{
		OrganizationName: req.OrganizationName,
		Email:            req.Email,
		Password:         req.Password,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, toAuthResponse(res), "Organization registered successfully")
}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, "Invalid login payload", err.Error())
		return
	}
	res, err := h.auth.Login(c.Request.Context(), service.LoginCommand{
		OrganizationSlug: req.OrganizationSlug,
		Email:            req.Email,
		Password:         req.Password,
		IP:               c.ClientIP(),
		UserAgent:        c.Request.UserAgent(),
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, toAuthResponse(res), "Login successful")
}

// Refresh handles POST /auth/refresh.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, "Invalid refresh payload", err.Error())
		return
	}
	res, err := h.auth.Refresh(c.Request.Context(), service.RefreshCommand{
		RefreshToken: req.RefreshToken,
		IP:           c.ClientIP(),
		UserAgent:    c.Request.UserAgent(),
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, toAuthResponse(res), "Token refreshed")
}

// Logout handles POST /auth/logout (authenticated).
func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, "Invalid logout payload", err.Error())
		return
	}
	userID := c.GetString(middleware.CtxUserID)
	orgID := c.GetString(middleware.CtxOrgID)
	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken, userID, orgID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, nil, "Logged out")
}

func toAuthResponse(res *service.AuthResult) dto.AuthResponse {
	return dto.AuthResponse{
		User: dto.NewUserResponse(res.User),
		Tokens: dto.TokenResponse{
			AccessToken:  res.Tokens.AccessToken,
			RefreshToken: res.Tokens.RefreshToken,
			TokenType:    res.Tokens.TokenType,
			ExpiresIn:    res.Tokens.ExpiresIn,
		},
	}
}
