package domain

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// EncodeSessionCursor renders a keyset position as an opaque base64 token.
func EncodeSessionCursor(c SessionCursor) string {
	raw := fmt.Sprintf("%d|%d", c.StartedAt.UnixNano(), c.ID)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeSessionCursor parses a token produced by EncodeSessionCursor.
func DecodeSessionCursor(token string) (SessionCursor, error) {
	if token == "" {
		return SessionCursor{}, fmt.Errorf("empty cursor")
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return SessionCursor{}, fmt.Errorf("decoding cursor: %w", err)
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return SessionCursor{}, fmt.Errorf("malformed cursor")
	}
	nanos, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return SessionCursor{}, fmt.Errorf("parsing cursor time: %w", err)
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return SessionCursor{}, fmt.Errorf("parsing cursor id: %w", err)
	}
	return SessionCursor{StartedAt: time.Unix(0, nanos).UTC(), ID: id}, nil
}
