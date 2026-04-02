package domain

import (
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// Email value object
type Email string

func NewEmail(raw string) (Email, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.Contains(raw, "@") || !strings.Contains(raw, ".") {
		return "", ErrInvalidEmail
	}
	return Email(strings.ToLower(raw)), nil
}

func (e Email) String() string { return string(e) }

// HashedPassword value object
type HashedPassword []byte

func NewHashedPassword(raw string) (HashedPassword, error) {
	if len(raw) < 8 {
		return nil, ErrWeakPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return HashedPassword(hash), nil
}

func RestoreHashedPassword(hash []byte) HashedPassword {
	return HashedPassword(hash)
}

func (p HashedPassword) Verify(raw string) bool {
	return bcrypt.CompareHashAndPassword(p, []byte(raw)) == nil
}
