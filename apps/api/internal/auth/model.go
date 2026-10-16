package auth

import (
	"net/mail"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/gits/atlas/api/internal/httpx"
)

type User struct {
	ID            uuid.UUID `json:"id" db:"id" format:"uuid"`
	Name          string    `json:"name" db:"name"`
	Email         string    `json:"email" db:"email"`
	EmailVerified bool      `json:"emailVerified" db:"email_verified"`
	Image         *string   `json:"image" db:"image" nullable:"true"`
	CreatedAt     time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time `json:"updatedAt" db:"updated_at"`
}

type Session struct {
	User      User      `json:"user"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type SignUpRequest struct {
	_        struct{} `additionalProperties:"true"`
	Name     string   `json:"name"`
	Email    string   `json:"email" example:"admin@example.com"`
	Password string   `json:"password"`
}

type SignInRequest struct {
	_        struct{} `additionalProperties:"true"`
	Email    string   `json:"email" example:"admin@example.com"`
	Password string   `json:"password" example:"password123"`
}

func (r *SignUpRequest) validate() error {
	var problems []string
	if n := utf8.RuneCountInString(r.Name); n < 1 || n > 100 {
		problems = append(problems, "name: must be 1-100 characters")
	}
	if addr, err := mail.ParseAddress(r.Email); err != nil || addr.Address != strings.TrimSpace(r.Email) {
		problems = append(problems, "email: must be a valid email")
	}
	if utf8.RuneCountInString(r.Email) > 254 {
		problems = append(problems, "email: must be at most 254 characters")
	}
	if n := utf8.RuneCountInString(r.Password); n < 8 || n > 128 {
		problems = append(problems, "password: must be 8-128 characters")
	}
	return validationError(problems)
}

func (r *SignInRequest) validate() error {
	var problems []string
	if n := utf8.RuneCountInString(r.Email); n < 1 || n > 254 {
		problems = append(problems, "email: must be 1-254 characters")
	}
	if n := utf8.RuneCountInString(r.Password); n < 1 || n > 128 {
		problems = append(problems, "password: must be 1-128 characters")
	}
	return validationError(problems)
}

func validationError(problems []string) error {
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return httpx.BadRequest(strings.Join(problems, "; "))
}
