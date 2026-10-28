// Package auth holds the token primitives shared by the session usecases
// (which mint tokens) and the HTTP middleware (which verifies them). Host
// tokens are stored hashed; session tokens are opaque high-entropy lookup keys.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

const tokenBytes = 32

func NewToken() (string, error) {
	b := make([]byte, tokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// EqualHash reports whether token hashes to want, in constant time.
func EqualHash(token, want string) bool {
	if want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(Hash(token)), []byte(want)) == 1
}

// EqualConst compares two secrets in constant time.
func EqualConst(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
