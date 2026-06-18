package service

import (
	"context"
	"strings"
	"time"

	"github.com/gocrm/pkg/pagination"
	"github.com/gocrm/services/auth/internal/domain"
)

// fakeRepo is an in-memory implementation of UserRepository + TokenRepository
// used for fast, deterministic unit tests.
type fakeRepo struct {
	orgsBySlug map[string]*domain.Organization
	users      map[string]*domain.User // by id
	rolesByID  map[string]*domain.Role
	userRoles  map[string]map[string]bool // userID -> set of roleIDs
	rolePerms  map[string][]string        // roleID -> perm codes
	roleNames  map[string]string          // roleID -> name
	tokens     map[string]*domain.RefreshToken // by id
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		orgsBySlug: map[string]*domain.Organization{},
		users:      map[string]*domain.User{},
		rolesByID:  map[string]*domain.Role{},
		userRoles:  map[string]map[string]bool{},
		rolePerms:  map[string][]string{},
		roleNames:  map[string]string{},
		tokens:     map[string]*domain.RefreshToken{},
	}
}

// seedOwnerRole registers a system "owner" role with the given permissions.
func (f *fakeRepo) seedOwnerRole(id string, perms []string) {
	f.rolesByID[id] = &domain.Role{ID: id, Name: domain.RoleOwner, IsSystem: true}
	f.roleNames[id] = domain.RoleOwner
	f.rolePerms[id] = perms
}

func (f *fakeRepo) CreateOrganizationWithOwner(_ context.Context, org *domain.Organization, owner *domain.User, ownerRoleName string) error {
	if _, ok := f.orgsBySlug[org.Slug]; ok {
		return domain.ErrEmailTaken
	}
	f.orgsBySlug[org.Slug] = org
	f.users[owner.ID] = owner
	// assign the owner role
	var roleID string
	for id, name := range f.roleNames {
		if name == ownerRoleName {
			roleID = id
			break
		}
	}
	if roleID == "" {
		return domain.ErrRoleNotFound
	}
	f.userRoles[owner.ID] = map[string]bool{roleID: true}
	return nil
}

func (f *fakeRepo) FindOrganizationBySlug(_ context.Context, slug string) (*domain.Organization, error) {
	if o, ok := f.orgsBySlug[slug]; ok {
		return o, nil
	}
	return nil, domain.ErrOrganizationNotFound
}

func (f *fakeRepo) FindUserByEmail(_ context.Context, orgID, email string) (*domain.User, error) {
	email = strings.ToLower(email)
	for _, u := range f.users {
		if u.OrganizationID == orgID && u.Email == email && u.DeletedAt == nil {
			return u, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

func (f *fakeRepo) FindUserByID(_ context.Context, orgID, id string) (*domain.User, error) {
	if u, ok := f.users[id]; ok && u.OrganizationID == orgID && u.DeletedAt == nil {
		return u, nil
	}
	return nil, domain.ErrUserNotFound
}

func (f *fakeRepo) CreateUser(_ context.Context, u *domain.User) error {
	for _, e := range f.users {
		if e.OrganizationID == u.OrganizationID && e.Email == u.Email {
			return domain.ErrEmailTaken
		}
	}
	f.users[u.ID] = u
	return nil
}

func (f *fakeRepo) UpdateUser(_ context.Context, u *domain.User) error {
	if _, ok := f.users[u.ID]; !ok {
		return domain.ErrUserNotFound
	}
	f.users[u.ID] = u
	return nil
}

func (f *fakeRepo) ListUsers(_ context.Context, orgID string, p pagination.Params) ([]domain.User, int64, error) {
	var out []domain.User
	for _, u := range f.users {
		if u.OrganizationID == orgID && u.DeletedAt == nil {
			out = append(out, *u)
		}
	}
	return out, int64(len(out)), nil
}

func (f *fakeRepo) SetLastLogin(_ context.Context, userID string, at time.Time) error {
	if u, ok := f.users[userID]; ok {
		u.LastLoginAt = &at
	}
	return nil
}

func (f *fakeRepo) ResolvePermissions(_ context.Context, userID string) ([]string, error) {
	seen := map[string]bool{}
	var perms []string
	for roleID := range f.userRoles[userID] {
		for _, p := range f.rolePerms[roleID] {
			if !seen[p] {
				seen[p] = true
				perms = append(perms, p)
			}
		}
	}
	return perms, nil
}

func (f *fakeRepo) ResolveRoleNames(_ context.Context, userID string) ([]string, error) {
	var names []string
	for roleID := range f.userRoles[userID] {
		names = append(names, f.roleNames[roleID])
	}
	return names, nil
}

func (f *fakeRepo) FindRoleByName(_ context.Context, _ , name string) (*domain.Role, error) {
	for id, n := range f.roleNames {
		if n == name {
			return f.rolesByID[id], nil
		}
	}
	return nil, domain.ErrRoleNotFound
}

func (f *fakeRepo) FindRoleByID(_ context.Context, _, id string) (*domain.Role, error) {
	if r, ok := f.rolesByID[id]; ok {
		return r, nil
	}
	return nil, domain.ErrRoleNotFound
}

func (f *fakeRepo) ListRoles(_ context.Context, _ string) ([]domain.Role, error) {
	var out []domain.Role
	for _, r := range f.rolesByID {
		out = append(out, *r)
	}
	return out, nil
}

func (f *fakeRepo) AssignRole(_ context.Context, userID, roleID, _ string) error {
	if f.userRoles[userID] == nil {
		f.userRoles[userID] = map[string]bool{}
	}
	f.userRoles[userID][roleID] = true
	return nil
}

func (f *fakeRepo) RemoveRole(_ context.Context, userID, roleID string) error {
	delete(f.userRoles[userID], roleID)
	return nil
}

// --- Token repository ---

func (f *fakeRepo) StoreRefreshToken(_ context.Context, t *domain.RefreshToken) error {
	f.tokens[t.ID] = t
	return nil
}

func (f *fakeRepo) FindRefreshTokenByHash(_ context.Context, hash string) (*domain.RefreshToken, error) {
	for _, t := range f.tokens {
		if t.TokenHash == hash {
			return t, nil
		}
	}
	return nil, domain.ErrRefreshNotFound
}

func (f *fakeRepo) RevokeRefreshToken(_ context.Context, id string) error {
	if t, ok := f.tokens[id]; ok {
		now := time.Now()
		t.RevokedAt = &now
	}
	return nil
}

func (f *fakeRepo) RevokeAllForUser(_ context.Context, userID string) error {
	now := time.Now()
	for _, t := range f.tokens {
		if t.UserID == userID && t.RevokedAt == nil {
			t.RevokedAt = &now
		}
	}
	return nil
}

// --- Publisher / Hasher / Clock fakes ---

type fakePublisher struct{ events []string }

func (p *fakePublisher) UserCreated(context.Context, *domain.User) error {
	p.events = append(p.events, "user.created")
	return nil
}
func (p *fakePublisher) UserUpdated(context.Context, *domain.User) error {
	p.events = append(p.events, "user.updated")
	return nil
}
func (p *fakePublisher) LoginSucceeded(context.Context, *domain.User, string, string) error {
	p.events = append(p.events, "auth.login")
	return nil
}
func (p *fakePublisher) LoggedOut(context.Context, string, string) error {
	p.events = append(p.events, "auth.logout")
	return nil
}

// plainHasher is a fast, non-cryptographic hasher for tests only.
type plainHasher struct{}

func (plainHasher) Hash(pw string) (string, error) { return "h:" + pw, nil }
func (plainHasher) Compare(hash, pw string) error {
	if hash == "h:"+pw {
		return nil
	}
	return domain.ErrInvalidCredentials
}

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }
