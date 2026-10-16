// Package seed creates the admin user.
package seed

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/gits/atlas/api/internal/auth"
	"github.com/gits/atlas/api/internal/db"
)

// Run creates the admin user if missing. It is idempotent.
func Run(ctx context.Context, d *db.DB, passwords *auth.Passwords, email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	hash, err := passwords.Hash(ctx, password)
	if err != nil {
		return err
	}
	created, err := db.Exec(ctx, d,
		`INSERT INTO users (id, name, email, email_verified, password_hash)
		 VALUES ($1, 'Admin', $2, true, $3) ON CONFLICT (email) DO NOTHING`,
		uuid.Must(uuid.NewV7()), email, hash)
	if err != nil {
		return err
	}
	if created > 0 {
		slog.Info("created admin user", "email", email)
	} else {
		slog.Info("admin user already exists", "email", email)
	}
	return nil
}
