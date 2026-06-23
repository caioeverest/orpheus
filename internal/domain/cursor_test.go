package domain

import (
	"testing"
	"time"
)

func TestSessionCursorRoundTrip(t *testing.T) {
	t.Parallel()
	want := SessionCursor{
		StartedAt: time.Date(2026, 6, 22, 18, 30, 15, 123456789, time.UTC),
		ID:        4242,
	}

	got, err := DecodeSessionCursor(EncodeSessionCursor(want))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.StartedAt.Equal(want.StartedAt) {
		t.Fatalf("StartedAt = %v, want %v", got.StartedAt, want.StartedAt)
	}
	if got.ID != want.ID {
		t.Fatalf("ID = %d, want %d", got.ID, want.ID)
	}
}

func TestDecodeSessionCursorRejectsGarbage(t *testing.T) {
	t.Parallel()
	for _, token := range []string{"", "!!!not-base64!!!", "Zm9v", "MTIz"} {
		if _, err := DecodeSessionCursor(token); err == nil {
			t.Errorf("DecodeSessionCursor(%q) = nil error, want error", token)
		}
	}
}
