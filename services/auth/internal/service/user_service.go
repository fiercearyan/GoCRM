package service

import (
	"context"

	"github.com/gocrm/pkg/apperror"
	"github.com/gocrm/pkg/cache"
	"github.com/gocrm/pkg/pagination"
	"github.com/gocrm/services/auth/internal/domain"
	"github.com/google/uuid"
)

// UserService implements tenant-scoped user and role-assignment use cases.
type UserService struct {
	users  UserRepository
	pub    Publisher
	hasher PasswordHasher
	cache  cache.Cache
	clock  Clock
}

// NewUserService wires a UserService.
func NewUserService(users UserRepository, pub Publisher, hasher PasswordHasher, c cache.Cache, clock Clock) *UserService {
	if clock == nil {
		clock = SystemClock()
	}
	return &UserService{users: users, pub: pub, hasher: hasher, cache: c, clock: clock}
}

// InviteCommand creates a new user in the caller's organization.
type InviteCommand struct {
	OrganizationID string
	ActorID        string
	Email          string
	Password       string
	FirstName      string
	LastName       string
}

// Invite creates a new user with an active status.
func (s *UserService) Invite(ctx context.Context, cmd InviteCommand) (*domain.User, error) {
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return nil, toAppError(err)
	}
	hash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return nil, toAppError(err)
	}
	now := s.clock.Now()
	u := &domain.User{
		ID:             uuid.NewString(),
		OrganizationID: cmd.OrganizationID,
		Email:          domain.NormalizeEmail(cmd.Email),
		PasswordHash:   hash,
		FirstName:      cmd.FirstName,
		LastName:       cmd.LastName,
		Status:         domain.StatusActive,
		Audit:          domain.Audit{CreatedAt: now, UpdatedAt: now, CreatedBy: &cmd.ActorID, UpdatedBy: &cmd.ActorID},
	}
	if err := s.users.CreateUser(ctx, u); err != nil {
		return nil, toAppError(err)
	}
	_ = s.pub.UserCreated(ctx, u)
	return u, nil
}

// Get returns a single user within the tenant, with roles/permissions resolved.
func (s *UserService) Get(ctx context.Context, orgID, userID string) (*domain.User, error) {
	u, err := s.users.FindUserByID(ctx, orgID, userID)
	if err != nil {
		return nil, toAppError(err)
	}
	if u.Roles, err = s.users.ResolveRoleNames(ctx, u.ID); err != nil {
		return nil, toAppError(err)
	}
	if u.Permissions, err = s.users.ResolvePermissions(ctx, u.ID); err != nil {
		return nil, toAppError(err)
	}
	return u, nil
}

// List returns a tenant-scoped, paginated list of users.
func (s *UserService) List(ctx context.Context, orgID string, p pagination.Params) ([]domain.User, int64, error) {
	users, total, err := s.users.ListUsers(ctx, orgID, p)
	if err != nil {
		return nil, 0, toAppError(err)
	}
	return users, total, nil
}

// UpdateCommand mutates a user's profile and/or status.
type UpdateCommand struct {
	OrganizationID string
	ActorID        string
	UserID         string
	FirstName      *string
	LastName       *string
	Status         *string
}

// Update applies partial changes to a user.
func (s *UserService) Update(ctx context.Context, cmd UpdateCommand) (*domain.User, error) {
	u, err := s.users.FindUserByID(ctx, cmd.OrganizationID, cmd.UserID)
	if err != nil {
		return nil, toAppError(err)
	}
	if cmd.FirstName != nil {
		u.FirstName = *cmd.FirstName
	}
	if cmd.LastName != nil {
		u.LastName = *cmd.LastName
	}
	if cmd.Status != nil {
		st := domain.UserStatus(*cmd.Status)
		if !st.Valid() {
			return nil, apperror.New(apperror.CodeValidation, "Invalid user status")
		}
		u.Status = st
	}
	u.UpdatedAt = s.clock.Now()
	u.UpdatedBy = &cmd.ActorID
	if err := s.users.UpdateUser(ctx, u); err != nil {
		return nil, toAppError(err)
	}
	s.invalidate(ctx, u.ID)
	_ = s.pub.UserUpdated(ctx, u)
	return u, nil
}

// AssignRole grants a role to a user and invalidates their cached permissions.
func (s *UserService) AssignRole(ctx context.Context, orgID, actorID, userID, roleID string) error {
	if _, err := s.users.FindUserByID(ctx, orgID, userID); err != nil {
		return toAppError(err)
	}
	if _, err := s.users.FindRoleByID(ctx, orgID, roleID); err != nil {
		return toAppError(err)
	}
	if err := s.users.AssignRole(ctx, userID, roleID, actorID); err != nil {
		return toAppError(err)
	}
	s.invalidate(ctx, userID)
	return nil
}

// RemoveRole revokes a role from a user and invalidates cached permissions.
func (s *UserService) RemoveRole(ctx context.Context, orgID, userID, roleID string) error {
	if _, err := s.users.FindUserByID(ctx, orgID, userID); err != nil {
		return toAppError(err)
	}
	if err := s.users.RemoveRole(ctx, userID, roleID); err != nil {
		return toAppError(err)
	}
	s.invalidate(ctx, userID)
	return nil
}

// ListRoles returns the roles available to a tenant (system + tenant-defined).
func (s *UserService) ListRoles(ctx context.Context, orgID string) ([]domain.Role, error) {
	roles, err := s.users.ListRoles(ctx, orgID)
	if err != nil {
		return nil, toAppError(err)
	}
	return roles, nil
}

func (s *UserService) invalidate(ctx context.Context, userID string) {
	if s.cache != nil {
		_ = s.cache.Delete(ctx, permsCacheKey(userID), "auth:user:"+userID)
	}
}
