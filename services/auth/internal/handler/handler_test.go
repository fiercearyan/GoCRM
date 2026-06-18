package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gocrm/pkg/health"
	"github.com/gocrm/pkg/jwt"
	"github.com/gocrm/pkg/logger"
	"github.com/gocrm/pkg/observability"
	"github.com/gocrm/services/auth/internal/handler"
	"github.com/gocrm/services/auth/internal/service"
	"github.com/gocrm/services/auth/internal/testsupport"
	"github.com/prometheus/client_golang/prometheus"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	repo := testsupport.NewInMemoryRepo()
	repo.SeedOwnerRole("role-owner", []string{"user:read", "user:manage", "role:read", "role:manage"})

	mgr, err := jwt.NewManager("handler-test-signing-key-123456", "gocrm-test", 15*time.Minute)
	if err != nil {
		t.Fatalf("jwt: %v", err)
	}
	authSvc := service.NewAuthService(service.AuthDeps{
		Users:      repo,
		Tokens:     repo,
		Publisher:  &testsupport.FakePublisher{},
		Hasher:     testsupport.PlainHasher{},
		JWT:        mgr,
		Clock:      testsupport.FixedClock{T: time.Now().UTC()},
		RefreshTTL: 720 * time.Hour,
	})
	userSvc := service.NewUserService(repo, &testsupport.FakePublisher{}, testsupport.PlainHasher{}, nil, testsupport.FixedClock{T: time.Now().UTC()})

	reg := prometheus.NewRegistry()
	return handler.NewRouter(handler.RouterDeps{
		Auth:        handler.NewAuthHandler(authSvc),
		Users:       handler.NewUserHandler(userSvc),
		Logger:      logger.New("auth-test", "error"),
		JWT:         mgr,
		Cache:       nil,
		Metrics:     observability.NewMetrics(reg, "auth-test"),
		Health:      health.New(reg),
		CORSOrigins: []string{"*"},
		LoginPerMin: 100,
		ServiceName: "auth-test",
	})
}

func doJSON(t *testing.T, r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRegister_ValidationError(t *testing.T) {
	r := newTestRouter(t)
	rec := doJSON(t, r, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"organization_name": "A", // too short, email missing
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["success"] != false {
		t.Errorf("expected success=false, got %v", resp["success"])
	}
}

func TestRegisterThenLogin_Envelope(t *testing.T) {
	r := newTestRouter(t)

	rec := doJSON(t, r, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"organization_name": "Acme Inc",
		"email":             "owner@acme.com",
		"password":          "password1",
		"first_name":        "Olivia",
		"last_name":         "Owner",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}

	var env struct {
		Success bool `json:"success"`
		Data    struct {
			Tokens struct {
				AccessToken string `json:"access_token"`
			} `json:"tokens"`
			User struct {
				Email    string   `json:"email"`
				Password string   `json:"password"`
				Perms    []string `json:"permissions"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !env.Success || env.Data.Tokens.AccessToken == "" {
		t.Fatalf("unexpected envelope: %s", rec.Body.String())
	}
	// Password must never be serialized in a response.
	if bytes.Contains(rec.Body.Bytes(), []byte("password_hash")) || env.Data.User.Password != "" {
		t.Error("response must not leak password fields")
	}

	login := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"organization_slug": "acme-inc",
		"email":             "owner@acme.com",
		"password":          "password1",
	})
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200; body=%s", login.Code, login.Body.String())
	}
}

func TestMe_Unauthenticated(t *testing.T) {
	r := newTestRouter(t)
	rec := doJSON(t, r, http.MethodGet, "/api/v1/me", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body=%s", rec.Code, rec.Body.String())
	}
}

func TestHealthEndpoint(t *testing.T) {
	r := newTestRouter(t)
	rec := doJSON(t, r, http.MethodGet, "/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", rec.Code)
	}
}
