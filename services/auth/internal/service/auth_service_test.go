package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gocrm/pkg/apperror"
	"github.com/gocrm/pkg/jwt"
	"github.com/gocrm/services/auth/internal/domain"
)

func newSUT(t *testing.T) (*AuthService, *fakeRepo, *fakePublisher) {
	t.Helper()
	repo := newFakeRepo()
	repo.seedOwnerRole("role-owner", []string{"user:manage", "user:read", "role:manage", "role:read"})
	pub := &fakePublisher{}
	mgr, err := jwt.NewManager("unit-test-signing-key-1234567890", "gocrm-test", 15*time.Minute)
	if err != nil {
		t.Fatalf("jwt manager: %v", err)
	}
	svc := NewAuthService(AuthDeps{
		Users:      repo,
		Tokens:     repo,
		Publisher:  pub,
		Hasher:     plainHasher{},
		JWT:        mgr,
		Clock:      fixedClock{t: time.Date(2026, 6, 18, 10, 0, 0, 0, time.UTC)},
		RefreshTTL: 720 * time.Hour,
	})
	return svc, repo, pub
}

func mustRegister(t *testing.T, svc *AuthService) *AuthResult {
	t.Helper()
	res, err := svc.Register(context.Background(), RegisterCommand{
		OrganizationName: "Acme Inc",
		Email:            "owner@acme.com",
		Password:         "password1",
		FirstName:        "Olivia",
		LastName:         "Owner",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return res
}

func assertCode(t *testing.T, err error, want apperror.Code) {
	t.Helper()
	var ae *apperror.Error
	if !errors.As(err, &ae) {
		t.Fatalf("expected *apperror.Error, got %v", err)
	}
	if ae.Code != want {
		t.Fatalf("error code = %s, want %s", ae.Code, want)
	}
}

func TestRegister_Success(t *testing.T) {
	svc, repo, pub := newSUT(t)
	res := mustRegister(t, svc)

	if res.Tokens.AccessToken == "" || res.Tokens.RefreshToken == "" {
		t.Fatal("expected non-empty tokens")
	}
	if res.User.Email != "owner@acme.com" {
		t.Errorf("email = %q", res.User.Email)
	}
	if len(res.User.Permissions) == 0 {
		t.Error("owner should inherit permissions from the owner role")
	}
	if _, err := repo.FindOrganizationBySlug(context.Background(), "acme-inc"); err != nil {
		t.Errorf("org not persisted: %v", err)
	}
	if len(pub.events) == 0 || pub.events[0] != "user.created" {
		t.Errorf("expected user.created event, got %v", pub.events)
	}
}

func TestRegister_WeakPassword(t *testing.T) {
	svc, _, _ := newSUT(t)
	_, err := svc.Register(context.Background(), RegisterCommand{
		OrganizationName: "Acme",
		Email:            "o@acme.com",
		Password:         "short",
		FirstName:        "A",
		LastName:         "B",
	})
	assertCode(t, err, apperror.CodeValidation)
}

func TestLogin_Success(t *testing.T) {
	svc, _, pub := newSUT(t)
	mustRegister(t, svc)

	res, err := svc.Login(context.Background(), LoginCommand{
		OrganizationSlug: "acme-inc",
		Email:            "owner@acme.com",
		Password:         "password1",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if res.Tokens.AccessToken == "" {
		t.Fatal("expected access token")
	}
	found := false
	for _, e := range pub.events {
		if e == "auth.login" {
			found = true
		}
	}
	if !found {
		t.Error("expected auth.login event")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, _, _ := newSUT(t)
	mustRegister(t, svc)
	_, err := svc.Login(context.Background(), LoginCommand{
		OrganizationSlug: "acme-inc",
		Email:            "owner@acme.com",
		Password:         "wrongpass1",
	})
	assertCode(t, err, apperror.CodeInvalidCreds)
}

func TestLogin_UnknownUser_NoEnumeration(t *testing.T) {
	svc, _, _ := newSUT(t)
	mustRegister(t, svc)
	_, err := svc.Login(context.Background(), LoginCommand{
		OrganizationSlug: "acme-inc",
		Email:            "ghost@acme.com",
		Password:         "password1",
	})
	// Must be identical to a wrong-password error to avoid user enumeration.
	assertCode(t, err, apperror.CodeInvalidCreds)
}

func TestLogin_UnknownOrg(t *testing.T) {
	svc, _, _ := newSUT(t)
	mustRegister(t, svc)
	_, err := svc.Login(context.Background(), LoginCommand{
		OrganizationSlug: "nope",
		Email:            "owner@acme.com",
		Password:         "password1",
	})
	assertCode(t, err, apperror.CodeNotFound)
}

func TestRefresh_RotatesAndInvalidatesOld(t *testing.T) {
	svc, _, _ := newSUT(t)
	reg := mustRegister(t, svc)

	res, err := svc.Refresh(context.Background(), RefreshCommand{RefreshToken: reg.Tokens.RefreshToken})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if res.Tokens.RefreshToken == reg.Tokens.RefreshToken {
		t.Fatal("refresh token should rotate")
	}

	// The old token must no longer be usable.
	if _, err := svc.Refresh(context.Background(), RefreshCommand{RefreshToken: reg.Tokens.RefreshToken}); err == nil {
		t.Fatal("expected error reusing the rotated token")
	}
}

func TestRefresh_ReuseDetectionRevokesChain(t *testing.T) {
	svc, repo, _ := newSUT(t)
	reg := mustRegister(t, svc)

	// First refresh rotates (revokes) the original.
	r2, err := svc.Refresh(context.Background(), RefreshCommand{RefreshToken: reg.Tokens.RefreshToken})
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	// Reusing the now-revoked original is treated as theft.
	_, err = svc.Refresh(context.Background(), RefreshCommand{RefreshToken: reg.Tokens.RefreshToken})
	assertCode(t, err, apperror.CodeTokenRevoked)

	// The whole chain (including the valid r2) must now be revoked.
	for _, tok := range repo.tokens {
		if tok.RevokedAt == nil {
			t.Fatalf("expected all tokens revoked after reuse detection")
		}
	}
	_ = r2
}

func TestRefresh_Expired(t *testing.T) {
	svc, repo, _ := newSUT(t)
	reg := mustRegister(t, svc)
	// Force the stored token to be expired.
	for _, tok := range repo.tokens {
		tok.ExpiresAt = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	_, err := svc.Refresh(context.Background(), RefreshCommand{RefreshToken: reg.Tokens.RefreshToken})
	assertCode(t, err, apperror.CodeTokenExpired)
}

func TestRefresh_UnknownToken(t *testing.T) {
	svc, _, _ := newSUT(t)
	mustRegister(t, svc)
	_, err := svc.Refresh(context.Background(), RefreshCommand{RefreshToken: "does-not-exist"})
	assertCode(t, err, apperror.CodeTokenRevoked)
}
