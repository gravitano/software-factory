package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters and PHC string format match the Rust `argon2` crate
// defaults (OWASP: 19 MiB, 2 passes, 1 lane), so hashes are interchangeable
// between the Go and Rust variants.
const (
	argonMemoryKiB = 19 * 1024
	argonTime      = 2
	argonThreads   = 1
	argonKeyLen    = 32
	saltLen        = 16
	maxConcurrent  = 2
)

var b64 = base64.RawStdEncoding

// Passwords hashes and verifies passwords. At most two operations run at once
// (~19 MiB each), so a burst of logins cannot exhaust memory or CPU.
type Passwords struct {
	permits chan struct{}
	// dummy is hashed on first use (not at startup) to keep idle memory low.
	dummy func() (string, error)
}

func NewPasswords() *Passwords {
	p := &Passwords{permits: make(chan struct{}, maxConcurrent)}
	p.dummy = sync.OnceValues(func() (string, error) {
		return p.Hash(context.Background(), "timing-equaliser")
	})
	return p
}

func (p *Passwords) acquire(ctx context.Context) (func(), error) {
	select {
	case p.permits <- struct{}{}:
		return func() { <-p.permits }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *Passwords) Hash(ctx context.Context, password string) (string, error) {
	release, err := p.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Verify checks password against hash. With an empty hash (unknown user) a
// dummy hash is checked anyway so response time does not reveal which emails
// exist.
func (p *Passwords) Verify(ctx context.Context, password, hash string) (bool, error) {
	target := hash
	if target == "" {
		dummy, err := p.dummy()
		if err != nil {
			return false, err
		}
		target = dummy
	}
	params, salt, want, err := decodeHash(target)
	if err != nil {
		return false, err
	}
	release, err := p.acquire(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	got := argon2.IDKey([]byte(password), salt, params.time, params.memory, params.threads, uint32(len(want)))
	return hash != "" && subtle.ConstantTimeCompare(got, want) == 1, nil
}

type argonParams struct {
	memory  uint32
	time    uint32
	threads uint8
}

func decodeHash(phc string) (argonParams, []byte, []byte, error) {
	var params argonParams
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return params, nil, nil, errors.New("unsupported password hash format")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return params, nil, nil, errors.New("unsupported argon2 version")
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &params.memory, &params.time, &params.threads); err != nil {
		return params, nil, nil, fmt.Errorf("invalid argon2 parameters: %w", err)
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return params, nil, nil, fmt.Errorf("invalid argon2 salt: %w", err)
	}
	key, err := b64.DecodeString(parts[5])
	if err != nil {
		return params, nil, nil, fmt.Errorf("invalid argon2 hash: %w", err)
	}
	return params, salt, key, nil
}
