package embed

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestServerServesEmbedPage(t *testing.T) {
	s := NewServer(OSTFiles{})
	if err := s.start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.stop(ctx)
	}()

	base := s.BaseURL()
	if !strings.HasPrefix(base, "http://localhost:") {
		t.Fatalf("BaseURL = %q, want localhost http origin", base)
	}

	resp, err := http.Get(base + "/embed")
	if err != nil {
		t.Fatalf("get embed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "YT.Player") {
		t.Errorf("embed page missing YT.Player bootstrap")
	}
}
