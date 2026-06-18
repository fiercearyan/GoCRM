package domain

import (
	"testing"
	"time"
)

func TestValidatePassword(t *testing.T) {
	cases := map[string]bool{
		"password1": true,
		"abc12345":  true,
		"short1":    false, // too short
		"password":  false, // no digit
		"12345678":  false, // no letter
	}
	for pw, ok := range cases {
		err := ValidatePassword(pw)
		if ok && err != nil {
			t.Errorf("ValidatePassword(%q) = %v, want nil", pw, err)
		}
		if !ok && err == nil {
			t.Errorf("ValidatePassword(%q) = nil, want error", pw)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Owner@Acme.COM "); got != "owner@acme.com" {
		t.Errorf("got %q", got)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Acme Inc":      "acme-inc",
		"  Hello World ": "hello-world",
		"A&B  Corp!":     "a-b-corp",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUserStatus_Valid(t *testing.T) {
	if !StatusActive.Valid() || UserStatus("bogus").Valid() {
		t.Fatal("status validity check failed")
	}
}

func TestUser_IsActive(t *testing.T) {
	u := &User{Status: StatusActive}
	if !u.IsActive() {
		t.Error("active user should be active")
	}
	now := time.Now()
	u.DeletedAt = &now
	if u.IsActive() {
		t.Error("soft-deleted user must not be active")
	}
}

func TestRefreshToken_Usable(t *testing.T) {
	now := time.Now()
	tok := &RefreshToken{ExpiresAt: now.Add(time.Hour)}
	if !tok.IsUsable(now) {
		t.Error("fresh token should be usable")
	}
	tok.ExpiresAt = now.Add(-time.Hour)
	if tok.IsUsable(now) {
		t.Error("expired token must not be usable")
	}
	tok.ExpiresAt = now.Add(time.Hour)
	tok.RevokedAt = &now
	if tok.IsUsable(now) {
		t.Error("revoked token must not be usable")
	}
}
