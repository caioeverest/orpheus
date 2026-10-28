package auth

import (
	"crypto/rand"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// MinPasswordLen is the shortest password the server accepts.
const MinPasswordLen = 8

// tempPasswordLen is the length of a generated temporary password.
const tempPasswordLen = 12

// tempAlphabet omits look-alike glyphs (0/O, 1/l/I) so a temp password can be
// read off a screen and typed without ambiguity.
const tempAlphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hashing password: %w", err)
	}
	return string(hash), nil
}

// CheckPassword reports whether password matches the stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// NewPassword returns a random temporary password.
func NewPassword() (string, error) {
	b := make([]byte, tempPasswordLen)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating password: %w", err)
	}
	for i := range b {
		b[i] = tempAlphabet[int(b[i])%len(tempAlphabet)]
	}
	return string(b), nil
}

// ValidatePassword enforces the minimum length rule.
func ValidatePassword(password string) error {
	if len(password) < MinPasswordLen {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}
