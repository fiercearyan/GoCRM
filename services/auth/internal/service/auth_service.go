package service

import (
	"context"
	"errors"
	"time"

	"github.com/gocrm/pkg/cache"
	"github.com/gocrm/pkg/jwt"
	"github.com/gocrm/services/auth/internal/domain"
	"github.com/google/uuid"
)

// Tokens is the credential set returned to clients on login/refresh.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int // access-token lifetime in seconds
}

// AuthResult bundles the authenticated user with freshly issued tokens.
type AuthResult struct {
	User   *domain.User
	Tokens Tokens
}

// RegisterCommand creates an organization plus its owner user.
type RegisterCommand struct {
	OrganizationName string
	Email            string
	Password         string
	FirstName        string
	LastName         string
}

// LoginCommand authenticates a user within an organization.
type LoginCommand struct {
	OrganizationSlug string
	Email            string
	Password         string
	IP               string
	UserAgent        string
}

// RefreshCommand exchanges a refresh token for a new token pair.
type RefreshCommand struct {
	RefreshToken string
	IP           string
	UserAgent    string
}

// AuthService implements authentication use cases.
type AuthService struct {
	users      UserRepository
	tokens     TokenRepository
	pub        Publisher
	hasher     PasswordHasher
	jwt        *jwt.Manager
	cache      cache.Cache
	clock      Clock
	refreshTTL time.Duration
	permTTL    time.Duration
}

// AuthDeps groups AuthService dependencies for explicit injection.
type AuthDeps struct {
	Users      UserRepository
	Tokens     TokenRepository
	Publisher  Publisher
	Hasher     PasswordHasher
	JWT        *jwt.Manager
	Cache      cache.Cache
	Clock      Clock
	RefreshTTL time.Duration
	PermTTL    time.Duration
}

// NewAuthService wires an AuthService. The cache may be nil (caching disabled).
func NewAuthService(d AuthDeps) *AuthService {
	clock := d.Clock
	if clock == nil {
		clock = SystemClock()
	}
	permTTL := d.PermTTL
	if permTTL <= 0 {
		permTTL = 5 * time.Minute
	}
	return &AuthService{
		users:      d.Users,
		tokens:     d.Tokens,
		pub:        d.Publisher,
		hasher:     d.Hasher,
		jwt:        d.JWT,
		cache:      d.Cache,
		clock:      clock,
		refreshTTL: d.RefreshTTL,
		permTTL:    permTTL,
	}
}

// Register creates a new tenant and its first (owner) user, then logs them in.
func (s *AuthService) Register(ctx context.Context, cmd RegisterCommand) (*AuthResult, error) {
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return nil, toAppError(err)
	}
	hash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return nil, toAppError(err)
	}

	now := s.clock.Now()
	org := &domain.Organization{
		ID:       uuid.NewString(),
		Name:     cmd.OrganizationName,
		Slug:     domain.Slugify(cmd.OrganizationName),
		Plan:     "free",
		IsActive: true,
		Audit:    domain.Audit{CreatedAt: now, UpdatedAt: now},
	}
	owner := &domain.User{
		ID:             uuid.NewString(),
		OrganizationID: org.ID,
		Email:          domain.NormalizeEmail(cmd.Email),
		PasswordHash:   hash,
		FirstName:      cmd.FirstName,
		LastName:       cmd.LastName,
		Status:         domain.StatusActive,
		Audit:          domain.Audit{CreatedAt: now, UpdatedAt: now},
	}
	org.CreatedBy = &owner.ID
	org.UpdatedBy = &owner.ID
	owner.CreatedBy = &owner.ID
	owner.UpdatedBy = &owner.ID

	if err := s.users.CreateOrganizationWithOwner(ctx, org, owner, domain.RoleOwner); err != nil {
		return nil, toAppError(err)
	}

	// Best-effort event; failure must not fail registration.
	_ = s.pub.UserCreated(ctx, owner)

	return s.issue(ctx, owner, cmd.Email, "")
}

// Login authenticates a user and issues tokens.
func (s *AuthService) Login(ctx context.Context, cmd LoginCommand) (*AuthResult, error) {
	org, err := s.users.FindOrganizationBySlug(ctx, cmd.OrganizationSlug)
	if err != nil {
		return nil, toAppError(err)
	}

	user, err := s.users.FindUserByEmail(ctx, org.ID, domain.NormalizeEmail(cmd.Email))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			// Avoid user enumeration: same error as a bad password.
			return nil, toAppError(domain.ErrInvalidCredentials)
		}
		return nil, toAppError(err)
	}
	if !user.IsActive() {
		return nil, toAppError(domain.ErrInvalidCredentials)
	}
	if err := s.hasher.Compare(user.PasswordHash, cmd.Password); err != nil {
		return nil, toAppError(domain.ErrInvalidCredentials)
	}

	if err := s.users.SetLastLogin(ctx, user.ID, s.clock.Now()); err != nil {
		return nil, toAppError(err)
	}
	_ = s.pub.LoginSucceeded(ctx, user, cmd.IP, cmd.UserAgent)

	return s.issue(ctx, user, cmd.IP, cmd.UserAgent)
}

// Refresh validates and rotates a refresh token, returning a new pair. Reuse of
// an already-revoked token is treated as theft and revokes the whole chain.
func (s *AuthService) Refresh(ctx context.Context, cmd RefreshCommand) (*AuthResult, error) {
	now := s.clock.Now()
	stored, err := s.tokens.FindRefreshTokenByHash(ctx, hashToken(cmd.RefreshToken))
	if err != nil {
		return nil, toAppError(domain.ErrRefreshNotFound)
	}
	if stored.IsRevoked() {
		// Reuse detection: revoke everything for this user.
		_ = s.tokens.RevokeAllForUser(ctx, stored.UserID)
		return nil, toAppError(domain.ErrRefreshRevoked)
	}
	if stored.IsExpired(now) {
		return nil, toAppError(domain.ErrRefreshExpired)
	}

	user, err := s.users.FindUserByID(ctx, stored.OrganizationID, stored.UserID)
	if err != nil {
		return nil, toAppError(err)
	}
	if !user.IsActive() {
		return nil, toAppError(domain.ErrUserInactive)
	}

	// Rotate: revoke the presented token before issuing the next one.
	if err := s.tokens.RevokeRefreshToken(ctx, stored.ID); err != nil {
		return nil, toAppError(err)
	}
	return s.issue(ctx, user, cmd.IP, cmd.UserAgent)
}

// Logout revokes the supplied refresh token and clears cached permissions.
func (s *AuthService) Logout(ctx context.Context, refreshToken, userID, orgID string) error {
	stored, err := s.tokens.FindRefreshTokenByHash(ctx, hashToken(refreshToken))
	if err == nil && stored != nil {
		_ = s.tokens.RevokeRefreshToken(ctx, stored.ID)
	}
	s.invalidatePermissions(ctx, userID)
	_ = s.pub.LoggedOut(ctx, userID, orgID)
	return nil
}

// issue resolves the user's roles/permissions, signs an access token, and
// stores a new rotating refresh token.
func (s *AuthService) issue(ctx context.Context, user *domain.User, ip, userAgent string) (*AuthResult, error) {
	roles, err := s.users.ResolveRoleNames(ctx, user.ID)
	if err != nil {
		return nil, toAppError(err)
	}
	perms, err := s.resolvePermissions(ctx, user.ID)
	if err != nil {
		return nil, toAppError(err)
	}
	user.Roles = roles
	user.Permissions = perms

	now := s.clock.Now()
	access, _, err := s.jwt.GenerateAccessToken(user.ID, user.OrganizationID, roles, perms, now)
	if err != nil {
		return nil, toAppError(err)
	}

	refreshPlain, err := generateOpaqueToken()
	if err != nil {
		return nil, toAppError(err)
	}
	rt := &domain.RefreshToken{
		ID:             uuid.NewString(),
		UserID:         user.ID,
		OrganizationID: user.OrganizationID,
		TokenHash:      hashToken(refreshPlain),
		UserAgent:      userAgent,
		IPAddress:      ip,
		ExpiresAt:      now.Add(s.refreshTTL),
		CreatedAt:      now,
	}
	if err := s.tokens.StoreRefreshToken(ctx, rt); err != nil {
		return nil, toAppError(err)
	}

	return &AuthResult{
		User: user,
		Tokens: Tokens{
			AccessToken:  access,
			RefreshToken: refreshPlain,
			TokenType:    "Bearer",
			ExpiresIn:    int(s.jwt.AccessTTL().Seconds()),
		},
	}, nil
}

// ValidateToken verifies an access token and returns its identity claims. Used
// by the gRPC introspection endpoint for other services and the gateway.
func (s *AuthService) ValidateToken(ctx context.Context, token string) (userID, orgID string, perms []string, err error) {
	claims, perr := s.jwt.Parse(token)
	if perr != nil {
		return "", "", nil, perr
	}
	return claims.Subject, claims.OrganizationID, claims.Permissions, nil
}

// PermissionsFor returns a user's effective permissions (cached).
func (s *AuthService) PermissionsFor(ctx context.Context, userID string) ([]string, error) {
	perms, err := s.resolvePermissions(ctx, userID)
	if err != nil {
		return nil, toAppError(err)
	}
	return perms, nil
}

// resolvePermissions reads through Redis (5-min TTL) to the database.
func (s *AuthService) resolvePermissions(ctx context.Context, userID string) ([]string, error) {
	key := permsCacheKey(userID)
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, key); err == nil {
			if perms, err := unmarshalStrings(cached); err == nil {
				return perms, nil
			}
		}
	}
	perms, err := s.users.ResolvePermissions(ctx, userID)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		if encoded, err := marshalStrings(perms); err == nil {
			_ = s.cache.Set(ctx, key, encoded, s.permTTL)
		}
	}
	return perms, nil
}

func (s *AuthService) invalidatePermissions(ctx context.Context, userID string) {
	if s.cache != nil {
		_ = s.cache.Delete(ctx, permsCacheKey(userID))
	}
}

func permsCacheKey(userID string) string { return "auth:perms:" + userID }
