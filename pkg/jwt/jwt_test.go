package jwt

import (
	"testing"
	"time"
)

func newTestManager(t *testing.T, ttl time.Duration) *Manager {
	t.Helper()
	m, err := NewManager("test-signing-key-not-a-real-secret", "gocrm-test", ttl)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	return m
}

func TestNewManager_RejectsEmptyKey(t *testing.T) {
	if _, err := NewManager("", "iss", time.Minute); err == nil {
		t.Fatal("expected error for empty signing key")
	}
}

func TestGenerateAndParse_RoundTrip(t *testing.T) {
	m := newTestManager(t, 15*time.Minute)
	now := time.Now()

	token, jti, err := m.GenerateAccessToken("user-1", "org-1", []string{"sales_rep"}, []string{"lead:read"}, now)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if jti == "" {
		t.Fatal("expected non-empty jti")
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Subject != "user-1" {
		t.Errorf("subject = %q, want user-1", claims.Subject)
	}
	if claims.OrganizationID != "org-1" {
		t.Errorf("org = %q, want org-1", claims.OrganizationID)
	}
	if len(claims.Permissions) != 1 || claims.Permissions[0] != "lead:read" {
		t.Errorf("permissions = %v, want [lead:read]", claims.Permissions)
	}
	if claims.ID != jti {
		t.Errorf("jti mismatch: claim %q vs returned %q", claims.ID, jti)
	}
}

func TestParse_Expired(t *testing.T) {
	m := newTestManager(t, time.Minute)
	past := time.Now().Add(-2 * time.Hour)
	token, _, err := m.GenerateAccessToken("u", "o", nil, nil, past)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err := m.Parse(token); err != ErrExpired {
		t.Fatalf("expected ErrExpired, got %v", err)
	}
}

func TestParse_TamperedSignature(t *testing.T) {
	m := newTestManager(t, time.Minute)
	other := newTestManagerWithKey(t, "a-different-key")
	token, _, _ := other.GenerateAccessToken("u", "o", nil, nil, time.Now())
	if _, err := m.Parse(token); err == nil {
		t.Fatal("expected error parsing token signed with a different key")
	}
}

func newTestManagerWithKey(t *testing.T, key string) *Manager {
	t.Helper()
	m, err := NewManager(key, "gocrm-test", time.Minute)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	return m
}
