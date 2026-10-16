// Package config loads the API configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL      string
	Host             string
	Port             int
	DBMaxConnections int32
	RunMigrations    bool
	SessionTTL       time.Duration
	CookieSecure     bool
	AllowSignup      bool
	// Sign-in/sign-up attempts per client IP per minute; 0 disables the limit.
	AuthRateLimitPerMinute int
	EnableDocs             bool
	LogLevel               slog.Level
}

// Default returns the configuration used when a variable is unset.
func Default() Config {
	return Config{
		Host:                   "0.0.0.0",
		Port:                   3002,
		DBMaxConnections:       5,
		RunMigrations:          true,
		SessionTTL:             168 * time.Hour,
		AuthRateLimitPerMinute: 30,
		LogLevel:               slog.LevelInfo,
	}
}

func FromEnv() (Config, error) {
	c := Default()
	c.DatabaseURL = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL must be set")
	}
	if v, ok := lookup("HOST"); ok {
		c.Host = v
	}
	ttlHours := int(c.SessionTTL / time.Hour)
	maxConns := int(c.DBMaxConnections)
	err := errors.Join(
		parse("PORT", &c.Port, strconv.Atoi),
		parse("DB_MAX_CONNECTIONS", &maxConns, strconv.Atoi),
		parse("RUN_MIGRATIONS", &c.RunMigrations, strconv.ParseBool),
		parse("SESSION_TTL_HOURS", &ttlHours, strconv.Atoi),
		parse("COOKIE_SECURE", &c.CookieSecure, strconv.ParseBool),
		parse("AUTH_ALLOW_SIGNUP", &c.AllowSignup, strconv.ParseBool),
		parse("AUTH_RATE_LIMIT_PER_MINUTE", &c.AuthRateLimitPerMinute, strconv.Atoi),
		parse("ENABLE_DOCS", &c.EnableDocs, strconv.ParseBool),
	)
	if err != nil {
		return c, err
	}
	c.DBMaxConnections = int32(maxConns)
	c.SessionTTL = time.Duration(ttlHours) * time.Hour
	c.LogLevel = LogLevel()
	return c, nil
}

// Port reads PORT on its own, for commands that need no other configuration.
func Port() (int, error) {
	port := Default().Port
	return port, parse("PORT", &port, strconv.Atoi)
}

// LogLevel reads LOG_LEVEL (debug, info, warn, error); defaults to info.
func LogLevel() slog.Level {
	var level slog.Level
	if v, ok := lookup("LOG_LEVEL"); ok && level.UnmarshalText([]byte(v)) == nil {
		return level
	}
	return slog.LevelInfo
}

func lookup(key string) (string, bool) {
	v := strings.TrimSpace(os.Getenv(key))
	return v, v != ""
}

func parse[T any](key string, dst *T, parseFn func(string) (T, error)) error {
	v, ok := lookup(key)
	if !ok {
		return nil
	}
	parsed, err := parseFn(v)
	if err != nil {
		return fmt.Errorf("invalid %s: %w", key, err)
	}
	*dst = parsed
	return nil
}
