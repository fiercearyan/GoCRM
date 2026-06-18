package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/httpx"
	"github.com/gocrm/pkg/middleware"
	"github.com/gocrm/pkg/pagination"
	"github.com/gocrm/services/auth/internal/dto"
	"github.com/gocrm/services/auth/internal/service"
)

// UserHandler serves user and role management endpoints.
type UserHandler struct {
	users *service.UserService
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

var (
	userSortable  = map[string]bool{"created_at": true, "email": true, "last_login_at": true}
	userFilters   = map[string]bool{"status": true}
)

// List handles GET /users.
func (h *UserHandler) List(c *gin.Context) {
	orgID := c.GetString(middleware.CtxOrgID)
	p := pagination.Parse(c.Request.URL.Query(), userSortable, userFilters)
	users, total, err := h.users.List(c.Request.Context(), orgID, p)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	out := make([]dto.UserResponse, 0, len(users))
	for i := range users {
		out = append(out, dto.NewUserResponse(&users[i]))
	}
	httpx.Paginated(c, out, pagination.NewMeta(p, total), "Users retrieved")
}

// Get handles GET /users/:id.
func (h *UserHandler) Get(c *gin.Context) {
	orgID := c.GetString(middleware.CtxOrgID)
	u, err := h.users.Get(c.Request.Context(), orgID, c.Param("id"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.NewUserResponse(u), "User retrieved")
}

// Invite handles POST /users.
func (h *UserHandler) Invite(c *gin.Context) {
	var req dto.InviteUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, "Invalid user payload", err.Error())
		return
	}
	u, err := h.users.Invite(c.Request.Context(), service.InviteCommand{
		OrganizationID: c.GetString(middleware.CtxOrgID),
		ActorID:        c.GetString(middleware.CtxUserID),
		Email:          req.Email,
		Password:       req.Password,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, dto.NewUserResponse(u), "User invited")
}

// Update handles PATCH /users/:id.
func (h *UserHandler) Update(c *gin.Context) {
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, "Invalid update payload", err.Error())
		return
	}
	u, err := h.users.Update(c.Request.Context(), service.UpdateCommand{
		OrganizationID: c.GetString(middleware.CtxOrgID),
		ActorID:        c.GetString(middleware.CtxUserID),
		UserID:         c.Param("id"),
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		Status:         req.Status,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.NewUserResponse(u), "User updated")
}

// AssignRole handles POST /users/:id/roles.
func (h *UserHandler) AssignRole(c *gin.Context) {
	var req dto.AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, "Invalid role payload", err.Error())
		return
	}
	err := h.users.AssignRole(c.Request.Context(),
		c.GetString(middleware.CtxOrgID),
		c.GetString(middleware.CtxUserID),
		c.Param("id"), req.RoleID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, nil, "Role assigned")
}

// RemoveRole handles DELETE /users/:id/roles/:roleId.
func (h *UserHandler) RemoveRole(c *gin.Context) {
	err := h.users.RemoveRole(c.Request.Context(),
		c.GetString(middleware.CtxOrgID),
		c.Param("id"), c.Param("roleId"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, nil, "Role removed")
}

// ListRoles handles GET /roles.
func (h *UserHandler) ListRoles(c *gin.Context) {
	roles, err := h.users.ListRoles(c.Request.Context(), c.GetString(middleware.CtxOrgID))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	out := make([]dto.RoleResponse, 0, len(roles))
	for _, r := range roles {
		out = append(out, dto.NewRoleResponse(r))
	}
	httpx.OK(c, out, "Roles retrieved")
}

// Me handles GET /me — returns the authenticated user's profile.
func (h *UserHandler) Me(c *gin.Context) {
	orgID := c.GetString(middleware.CtxOrgID)
	userID := c.GetString(middleware.CtxUserID)
	u, err := h.users.Get(c.Request.Context(), orgID, userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.NewUserResponse(u), "Current user")
}
