// Package auth implements session authentication: sign-up/in/out, the session
// endpoint and the middleware guarding admin routes.
package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/hashicorp/golang-lru/v2/expirable"

	"github.com/gits/atlas/api/internal/config"
	"github.com/gits/atlas/api/internal/db"
	"github.com/gits/atlas/api/internal/httpx"
	"github.com/gits/atlas/api/internal/ratelimit"
)

const (
	cacheSize = 10_000
	cacheTTL  = 60 * time.Second
)

// SessionSecurity marks an operation as requiring the session cookie.
var SessionSecurity = []map[string][]string{{CookieName: {}}}

type Service struct {
	db        *db.DB
	cfg       config.Config
	passwords *Passwords
	cache     *expirable.LRU[tokenHash, cachedSession]
	limiter   *ratelimit.Limiter
}

func NewService(d *db.DB, cfg config.Config, passwords *Passwords) *Service {
	return &Service{
		db:        d,
		cfg:       cfg,
		passwords: passwords,
		cache:     expirable.NewLRU[tokenHash, cachedSession](cacheSize, nil, cacheTTL),
		limiter:   ratelimit.New(cfg.AuthRateLimitPerMinute, time.Minute),
	}
}

// requestMeta carries caller details resolved from the raw request; it adds no
// documented parameters.
type requestMeta struct {
	ip        string
	userAgent string
	token     string
}

func (m *requestMeta) Resolve(ctx huma.Context) []error {
	m.ip = httpx.ClientIP(ctx.Header("X-Forwarded-For"), ctx.RemoteAddr())
	m.userAgent = ctx.Header("User-Agent")
	if len(m.userAgent) > 512 {
		m.userAgent = m.userAgent[:512]
	}
	m.token = tokenFromCookies(ctx.Header("Cookie"))
	return nil
}

type signUpInput struct {
	requestMeta
	Body SignUpRequest
}

type signInInput struct {
	requestMeta
	Body SignInRequest
}

type metaInput struct {
	requestMeta
}

type sessionOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      Session
}

type signOutOutput struct {
	SetCookie string `header:"Set-Cookie"`
}

func (s *Service) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:   "sign-up",
		Method:        http.MethodPost,
		Path:          "/api/auth/sign-up",
		Summary:       "Create an account and sign in (disabled unless AUTH_ALLOW_SIGNUP=true)",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{400, 403, 409, 429},
	}, s.signUp)
	huma.Register(api, huma.Operation{
		OperationID: "sign-in",
		Method:      http.MethodPost,
		Path:        "/api/auth/sign-in",
		Summary:     "Sign in with email and password",
		Tags:        []string{"Auth"},
		Errors:      []int{400, 401, 429},
	}, s.signIn)
	huma.Register(api, huma.Operation{
		OperationID:   "sign-out",
		Method:        http.MethodPost,
		Path:          "/api/auth/sign-out",
		Summary:       "Sign out: deletes the session and clears the cookie",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusNoContent,
	}, s.signOut)
	huma.Register(api, huma.Operation{
		OperationID: "get-session",
		Method:      http.MethodGet,
		Path:        "/api/auth/session",
		Summary:     "Current session; also refreshes the cookie's lifetime",
		Tags:        []string{"Auth"},
		Security:    SessionSecurity,
		Errors:      []int{401},
	}, s.session)
}

// Require is huma middleware that rejects requests without a valid session.
func (s *Service) Require(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		token := tokenFromCookies(ctx.Header("Cookie"))
		if token == "" {
			writeErr(api, ctx, httpx.Unauthorized("Not authenticated"))
			return
		}
		session, err := s.resolve(ctx.Context(), token)
		if err != nil {
			writeErr(api, ctx, httpx.FromError(err))
			return
		}
		if session == nil {
			writeErr(api, ctx, httpx.Unauthorized("Invalid or expired session"))
			return
		}
		next(ctx)
	}
}

func writeErr(api huma.API, ctx huma.Context, err error) {
	status := err.(huma.StatusError)
	_ = huma.WriteErr(api, ctx, status.GetStatus(), status.Error())
}

func (s *Service) signUp(ctx context.Context, in *signUpInput) (*sessionOutput, error) {
	if err := in.Body.validate(); err != nil {
		return nil, err
	}
	if !s.cfg.AllowSignup {
		return nil, httpx.Forbidden("Sign-up is disabled")
	}
	if !s.limiter.Allow(in.ip) {
		return nil, httpx.TooManyRequests()
	}
	hash, err := s.passwords.Hash(ctx, in.Body.Password)
	if err != nil {
		return nil, httpx.FromError(err)
	}
	email := strings.ToLower(strings.TrimSpace(in.Body.Email))
	user, err := insertUser(ctx, s.db, strings.TrimSpace(in.Body.Name), email, hash)
	if err != nil {
		return nil, httpx.FromError(err)
	}
	return s.startSession(ctx, *user, in.requestMeta)
}

func (s *Service) signIn(ctx context.Context, in *signInInput) (*sessionOutput, error) {
	if err := in.Body.validate(); err != nil {
		return nil, err
	}
	if !s.limiter.Allow(in.ip) {
		return nil, httpx.TooManyRequests()
	}
	email := strings.ToLower(strings.TrimSpace(in.Body.Email))
	found, err := findByEmail(ctx, s.db, email)
	if err != nil {
		return nil, httpx.FromError(err)
	}
	var hash string
	if found != nil {
		hash = found.PasswordHash
	}
	valid, err := s.passwords.Verify(ctx, in.Body.Password, hash)
	if err != nil {
		return nil, httpx.FromError(err)
	}
	if !valid {
		return nil, httpx.Unauthorized("Invalid email or password")
	}
	return s.startSession(ctx, found.User, in.requestMeta)
}

func (s *Service) signOut(ctx context.Context, in *metaInput) (*signOutOutput, error) {
	if in.token != "" {
		hash := hashToken(in.token)
		if err := deleteSession(ctx, s.db, hash); err != nil {
			return nil, httpx.FromError(err)
		}
		s.cache.Remove(hash)
	}
	return &signOutOutput{SetCookie: sessionCookie("", 0, s.cfg.CookieSecure)}, nil
}

func (s *Service) session(ctx context.Context, in *metaInput) (*sessionOutput, error) {
	if in.token == "" {
		return nil, httpx.Unauthorized("Not authenticated")
	}
	session, err := s.resolve(ctx, in.token)
	if err != nil {
		return nil, httpx.FromError(err)
	}
	if session == nil {
		return nil, httpx.Unauthorized("Invalid or expired session")
	}
	return &sessionOutput{
		SetCookie: sessionCookie(in.token, time.Until(session.expiresAt), s.cfg.CookieSecure),
		Body:      Session{User: session.user, ExpiresAt: session.expiresAt.UTC()},
	}, nil
}

func (s *Service) startSession(ctx context.Context, user User, meta requestMeta) (*sessionOutput, error) {
	token, hash, err := newToken()
	if err != nil {
		return nil, httpx.FromError(err)
	}
	expiresAt := time.Now().UTC().Add(s.cfg.SessionTTL)
	if err := insertSession(ctx, s.db, hash, user.ID, expiresAt, meta.ip, meta.userAgent); err != nil {
		return nil, httpx.FromError(err)
	}
	return &sessionOutput{
		SetCookie: sessionCookie(token, s.cfg.SessionTTL, s.cfg.CookieSecure),
		Body:      Session{User: user, ExpiresAt: expiresAt},
	}, nil
}

// CleanupExpired deletes expired sessions every interval until ctx is done.
func CleanupExpired(ctx context.Context, d *db.DB, interval time.Duration, log func(deleted int64, err error)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log(DeleteExpiredSessions(ctx, d))
		}
	}
}
