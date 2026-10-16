package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"time"
)

const CookieName = "atlas_session"

// tokenHash is the SHA-256 of a session token; the only form stored.
type tokenHash [32]byte

type cachedSession struct {
	user      User
	expiresAt time.Time
}

// newToken returns a random token (sent to the client) and its hash (stored).
func newToken() (string, tokenHash, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", tokenHash{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token), nil
}

func hashToken(token string) tokenHash { return sha256.Sum256([]byte(token)) }

// tokenFromCookies extracts the session token from a Cookie header.
func tokenFromCookies(header string) string {
	cookies, err := http.ParseCookie(header)
	if err != nil {
		return ""
	}
	for _, c := range cookies {
		if c.Name == CookieName && c.Value != "" {
			return c.Value
		}
	}
	return ""
}

func sessionCookie(token string, maxAge time.Duration, secure bool) string {
	cookie := fmt.Sprintf("%s=%s; HttpOnly; SameSite=Lax; Path=/; Max-Age=%d",
		CookieName, token, max(int64(maxAge/time.Second), 0))
	if secure {
		cookie += "; Secure"
	}
	return cookie
}

// resolve looks the session up in the cache first, then the database. Sessions
// past half their lifetime are extended (sliding expiry).
func (s *Service) resolve(ctx context.Context, token string) (*cachedSession, error) {
	hash := hashToken(token)
	now := time.Now()
	session, ok := s.cache.Get(hash)
	if !ok || !session.expiresAt.After(now) {
		found, err := findSession(ctx, s.db, hash)
		if err != nil {
			return nil, err
		}
		if found == nil {
			s.cache.Remove(hash)
			return nil, nil
		}
		session = cachedSession{user: found.User, expiresAt: found.ExpiresAt}
		s.cache.Add(hash, session)
	}

	if session.expiresAt.Sub(now) < s.cfg.SessionTTL/2 {
		expiresAt, ok, err := extendSession(ctx, s.db, hash, now.Add(s.cfg.SessionTTL))
		if err != nil {
			return nil, err
		}
		if !ok {
			s.cache.Remove(hash)
			return nil, nil
		}
		session.expiresAt = expiresAt
		s.cache.Add(hash, session)
	}
	return &session, nil
}
