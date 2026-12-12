package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLoginSetsSecureSessionAndCSRFCookiesWithoutReturningTokens(t *testing.T) {
	clock := &testClock{now: time.Now().UTC()}
	cfg := testSecurity(clock)
	hash, _ := HashPassword("A secure password 2026!", cfg)
	verified := clock.now
	store := &fakeStore{account: Account{ID: 1, Username: "admin", UsernameNorm: "admin", Email: "admin@example.com", EmailNorm: "admin@example.com", PasswordHash: hash, Role: RoleAdmin, Status: StatusActive, EmailVerifiedAt: &verified}}
	handler := NewHandler(NewService(store, cfg, nil, nil)).Router()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"A secure password 2026!"}`))
	req.Header.Set("Origin", "http://example.com")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "session_token") || strings.Contains(body, "csrf_token") {
		t.Fatal("session credentials were returned in JSON")
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("got %d cookies, want session and csrf cookies", len(cookies))
	}
	for _, cookie := range cookies {
		if cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
			t.Fatalf("cookie %s has unsafe attributes: %+v", cookie.Name, cookie)
		}
		if cookie.Name == cfg.SessionCookieName && !cookie.HttpOnly {
			t.Fatal("session cookie is not HttpOnly")
		}
	}
}

func TestAuthRouterRejectsPublicRegistrationAndCrossSiteMutation(t *testing.T) {
	service := NewService(&fakeStore{}, testSecurity(&testClock{now: time.Now()}), nil, nil)
	handler := NewHandler(service).Router()
	for _, test := range []struct {
		path   string
		origin string
		want   int
	}{
		{path: "/api/v1/auth/register", want: http.StatusNotFound},
		{path: "/api/v1/auth/login", origin: "https://evil.example", want: http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(`{}`))
		if test.origin != "" {
			req.Header.Set("Origin", test.origin)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != test.want {
			t.Fatalf("%s got status %d, want %d", test.path, rec.Code, test.want)
		}
	}
}

var _ Store = (*fakeStore)(nil)
