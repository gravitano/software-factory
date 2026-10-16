package app_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/gits/atlas/api/internal/app"
	"github.com/gits/atlas/api/internal/auth"
	"github.com/gits/atlas/api/internal/config"
	"github.com/gits/atlas/api/internal/db"
	"github.com/gits/atlas/api/internal/seed"
)

const (
	adminEmail    = "admin@example.com"
	adminPassword = "password123"
)

type harness struct {
	t       *testing.T
	handler http.Handler
	db      *db.DB
}

type response struct {
	status  int
	headers http.Header
	body    map[string]any
	raw     string
}

// newHarness creates a fresh database (migrated and seeded) and the API
// handler on top of it. Tests are skipped without DATABASE_URL.
func newHarness(t *testing.T, configure ...func(*config.Config)) *harness {
	t.Helper()
	t.Parallel()
	adminURL := os.Getenv("DATABASE_URL")
	if adminURL == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()

	name := "test_" + randomHex(8)
	adminConn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminConn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = adminConn.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
		_ = adminConn.Close(ctx)
	})

	testURL, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	testURL.Path = "/" + name
	database, err := db.Connect(ctx, testURL.String(), 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	if err := database.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := seed.Run(ctx, database, auth.NewPasswords(), adminEmail, adminPassword); err != nil {
		t.Fatal(err)
	}

	cfg := config.Default()
	for _, fn := range configure {
		fn(&cfg)
	}
	return &harness{t: t, handler: app.New(database, cfg), db: database}
}

func (h *harness) send(method, path string, body any, cookie string) response {
	h.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			h.t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	return h.do(req)
}

func (h *harness) do(req *http.Request) response {
	h.t.Helper()
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	res := response{status: rec.Code, headers: rec.Header(), raw: rec.Body.String()}
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") && rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &res.body); err != nil {
			h.t.Fatalf("decode %s: %v", res.raw, err)
		}
	}
	return res
}

// signIn returns the "name=value" pair of the session cookie.
func (h *harness) signIn() string {
	h.t.Helper()
	res := h.send(http.MethodPost, "/api/auth/sign-in", map[string]any{"email": adminEmail, "password": adminPassword}, "")
	if res.status != http.StatusOK {
		h.t.Fatalf("sign-in: %d %s", res.status, res.raw)
	}
	return cookiePair(res.headers.Get("Set-Cookie"))
}

func cookiePair(setCookie string) string {
	pair, _, _ := strings.Cut(setCookie, ";")
	return pair
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func expectStatus(t *testing.T, res response, want int) {
	t.Helper()
	if res.status != want {
		t.Fatalf("status = %d, want %d; body: %s", res.status, want, res.raw)
	}
}

func expectError(t *testing.T, res response, status int, message string) {
	t.Helper()
	expectStatus(t, res, status)
	if res.body["error"] != message || res.body["statusCode"] != float64(status) {
		t.Fatalf("body = %s, want error %q with statusCode %d", res.raw, message, status)
	}
}
