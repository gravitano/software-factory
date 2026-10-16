package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/gits/atlas/api/internal/db"
)

const userColumns = "id, name, email, email_verified, image, created_at, updated_at"

type userWithPassword struct {
	User
	PasswordHash string `db:"password_hash"`
}

type sessionRow struct {
	User
	ExpiresAt time.Time `db:"expires_at"`
}

func findByEmail(ctx context.Context, d *db.DB, email string) (*userWithPassword, error) {
	return db.One[userWithPassword](ctx, d,
		"SELECT "+userColumns+", password_hash FROM users WHERE email = $1", email)
}

func insertUser(ctx context.Context, d *db.DB, name, email, passwordHash string) (*User, error) {
	return db.One[User](ctx, d,
		"INSERT INTO users (id, name, email, password_hash) VALUES ($1, $2, $3, $4) RETURNING "+userColumns,
		uuid.Must(uuid.NewV7()), name, email, passwordHash)
}

func insertSession(ctx context.Context, d *db.DB, hash tokenHash, userID uuid.UUID, expiresAt time.Time, ip, userAgent string) error {
	_, err := db.Exec(ctx, d,
		`INSERT INTO sessions (id, token_hash, user_id, expires_at, ip_address, user_agent)
		 VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))`,
		uuid.Must(uuid.NewV7()), hash[:], userID, expiresAt, ip, userAgent)
	return err
}

func findSession(ctx context.Context, d *db.DB, hash tokenHash) (*sessionRow, error) {
	return db.One[sessionRow](ctx, d,
		`SELECT u.id, u.name, u.email, u.email_verified, u.image, u.created_at, u.updated_at, s.expires_at
		 FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`, hash[:])
}

// extendSession moves the expiry forward; ok is false if the session is gone.
func extendSession(ctx context.Context, d *db.DB, hash tokenHash, expiresAt time.Time) (time.Time, bool, error) {
	updated, err := db.Scalar[time.Time](ctx, d,
		"UPDATE sessions SET expires_at = $2 WHERE token_hash = $1 RETURNING expires_at", hash[:], expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	return updated, err == nil, err
}

func deleteSession(ctx context.Context, d *db.DB, hash tokenHash) error {
	_, err := db.Exec(ctx, d, "DELETE FROM sessions WHERE token_hash = $1", hash[:])
	return err
}

func DeleteExpiredSessions(ctx context.Context, d *db.DB) (int64, error) {
	return db.Exec(ctx, d, "DELETE FROM sessions WHERE expires_at <= now()")
}
