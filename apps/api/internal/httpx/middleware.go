package httpx

import (
	"context"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	BodyLimitBytes = 1 << 20
	RequestTimeout = 10 * time.Second
)

// Chain wraps the router with the global middleware stack.
func Chain(h http.Handler) http.Handler {
	h = rejectNonJSONMutations(h)
	h = limitBody(h)
	h = timeout(h)
	h = logRequests(h)
	return recoverPanics(h)
}

// NotFoundHandler is the fallback for unmatched routes.
func NotFoundHandler(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, http.StatusNotFound, "Not found")
}

func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				slog.Error("handler panicked", "panic", rec, "path", r.URL.Path)
				WriteError(w, http.StatusInternalServerError, "Internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func timeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), RequestTimeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, BodyLimitBytes)
		next.ServeHTTP(w, r)
	})
}

// rejectNonJSONMutations is CSRF hardening: a mutation that carries a body type
// other than JSON (e.g. a cross-site HTML form post) is rejected before routing.
// Mutations without a Content-Type (sign-out, DELETE) pass through.
func rejectNonJSONMutations(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if ct := r.Header.Get("Content-Type"); ct != "" {
				if media, _, err := mime.ParseMediaType(ct); err != nil || media != "application/json" {
					WriteError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slog.Default().Enabled(r.Context(), slog.LevelDebug) {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Debug("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration", time.Since(start))
	})
}

// ClientIP returns the caller's address. The API runs behind Caddy (never
// exposed directly), which appends the real peer to X-Forwarded-For, so the
// rightmost entry cannot be spoofed by the client. Without the header, the TCP
// peer address is used.
func ClientIP(forwardedFor, remoteAddr string) string {
	if i := strings.LastIndexByte(forwardedFor, ','); i >= 0 {
		forwardedFor = forwardedFor[i+1:]
	}
	if ip := strings.TrimSpace(forwardedFor); ip != "" {
		return truncate(ip, 64)
	}
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		return host
	}
	return remoteAddr
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}
