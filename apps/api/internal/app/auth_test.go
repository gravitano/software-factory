package app_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gits/atlas/api/internal/config"
)

func TestSignInSetsCookieAndSessionResolves(t *testing.T) {
	h := newHarness(t)
	res := h.send(http.MethodPost, "/api/auth/sign-in",
		map[string]any{"email": "Admin@Example.com ", "password": adminPassword}, "")
	expectStatus(t, res, http.StatusOK)
	user := res.body["user"].(map[string]any)
	if user["email"] != adminEmail {
		t.Fatalf("email = %v", user["email"])
	}
	if _, leaked := user["passwordHash"]; leaked {
		t.Fatal("password hash leaked")
	}
	setCookie := res.headers.Get("Set-Cookie")
	if !strings.HasPrefix(setCookie, "atlas_session=") ||
		!strings.Contains(setCookie, "HttpOnly") || !strings.Contains(setCookie, "SameSite=Lax") {
		t.Fatalf("Set-Cookie = %q", setCookie)
	}

	session := h.send(http.MethodGet, "/api/auth/session", nil, cookiePair(setCookie))
	expectStatus(t, session, http.StatusOK)
	if session.body["user"].(map[string]any)["email"] != adminEmail {
		t.Fatalf("session body = %s", session.raw)
	}
}

func TestSignInRejectsBadCredentials(t *testing.T) {
	h := newHarness(t)
	for _, creds := range [][2]string{{adminEmail, "wrong-password"}, {"nobody@example.com", adminPassword}} {
		res := h.send(http.MethodPost, "/api/auth/sign-in", map[string]any{"email": creds[0], "password": creds[1]}, "")
		expectError(t, res, http.StatusUnauthorized, "Invalid email or password")
	}
}

func TestSignOutInvalidatesSession(t *testing.T) {
	h := newHarness(t)
	cookie := h.signIn()
	res := h.send(http.MethodPost, "/api/auth/sign-out", nil, cookie)
	expectStatus(t, res, http.StatusNoContent)
	if !strings.Contains(res.headers.Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("Set-Cookie = %q", res.headers.Get("Set-Cookie"))
	}
	expectStatus(t, h.send(http.MethodGet, "/api/auth/session", nil, cookie), http.StatusUnauthorized)
}

func TestSignUpIsDisabledByDefault(t *testing.T) {
	h := newHarness(t)
	body := map[string]any{"name": "New", "email": "new@example.com", "password": "password123"}
	expectError(t, h.send(http.MethodPost, "/api/auth/sign-up", body, ""), http.StatusForbidden, "Sign-up is disabled")
}

func TestSignUpWhenEnabled(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.AllowSignup = true })
	body := map[string]any{"name": "New", "email": "New@Example.com", "password": "password123"}
	res := h.send(http.MethodPost, "/api/auth/sign-up", body, "")
	expectStatus(t, res, http.StatusCreated)
	if res.body["user"].(map[string]any)["email"] != "new@example.com" {
		t.Fatalf("body = %s", res.raw)
	}
	expectError(t, h.send(http.MethodPost, "/api/auth/sign-up", body, ""), http.StatusConflict, "Email already registered")

	invalid := map[string]any{"name": "", "email": "not-an-email", "password": "short"}
	expectStatus(t, h.send(http.MethodPost, "/api/auth/sign-up", invalid, ""), http.StatusBadRequest)
}

func TestAuthIsRateLimitedPerIP(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.AuthRateLimitPerMinute = 3 })
	signIn := func(forwardedFor string) response {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/sign-in", strings.NewReader(`{"email":"x@example.com","password":"whatever"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", forwardedFor)
		return h.do(req)
	}
	for range 3 {
		expectStatus(t, signIn("198.51.100.7"), http.StatusUnauthorized)
	}
	res := signIn("198.51.100.7")
	expectError(t, res, http.StatusTooManyRequests, "Too many requests, try again later")
	if res.headers.Get("Retry-After") != "60" {
		t.Fatalf("Retry-After = %q", res.headers.Get("Retry-After"))
	}
	// Only the rightmost (proxy-appended) entry counts.
	expectStatus(t, signIn("198.51.100.7, 203.0.113.9"), http.StatusUnauthorized)
}
