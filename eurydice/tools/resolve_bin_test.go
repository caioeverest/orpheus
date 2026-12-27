package tools

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/caioeverest/orpheus/eurydice/config"
	"github.com/caioeverest/orpheus/eurydice/paths"
	"github.com/caioeverest/orpheus/internal/domain"
)

func TestResolverPrefersConfiguredBinary(t *testing.T) {
	cfg := config.Config{YtDlpPath: "/custom/yt-dlp"}
	resolver := NewResolver(&paths.Paths{CacheDir: t.TempDir()}, cfg, time.Now)
	if got, err := resolver.YtDlp(); err != nil || got != cfg.YtDlpPath {
		t.Fatalf("YtDlp() = %q, %v, want configured path", got, err)
	}
}

type fakeResolver struct {
	available   bool
	path        string
	ensureErr   error
	ensureCalls int
}

func (f *fakeResolver) YtDlp() (string, error) {
	if f.available {
		return f.path, nil
	}
	return "", domain.ErrToolNotFound
}

func (f *fakeResolver) EnsureBinaries(_ context.Context) error {
	f.ensureCalls++
	if f.ensureErr != nil {
		return f.ensureErr
	}
	f.available = true
	return nil
}

func TestResolveBinUsesCachedBinaryWithoutEnsuring(t *testing.T) {
	t.Parallel()
	f := &fakeResolver{available: true, path: "/cache/yt-dlp"}
	y := &YtDlp{resolver: f}

	bin, err := y.resolveBin(context.Background())
	if err != nil {
		t.Fatalf("resolveBin err = %v", err)
	}
	if bin != "/cache/yt-dlp" {
		t.Errorf("bin = %q, want /cache/yt-dlp", bin)
	}
	if f.ensureCalls != 0 {
		t.Errorf("ensureCalls = %d, want 0 when already resolvable", f.ensureCalls)
	}
}

func TestResolveBinDownloadsWhenMissing(t *testing.T) {
	t.Parallel()
	f := &fakeResolver{available: false, path: "/cache/yt-dlp"}
	y := &YtDlp{resolver: f}

	bin, err := y.resolveBin(context.Background())
	if err != nil {
		t.Fatalf("resolveBin err = %v", err)
	}
	if bin != "/cache/yt-dlp" {
		t.Errorf("bin = %q, want /cache/yt-dlp after ensure", bin)
	}
	if f.ensureCalls != 1 {
		t.Errorf("ensureCalls = %d, want 1 self-heal", f.ensureCalls)
	}
}

func TestResolveBinReturnsErrorWhenEnsureFails(t *testing.T) {
	t.Parallel()
	wantErr := errors.New("offline")
	f := &fakeResolver{available: false, ensureErr: wantErr}
	y := &YtDlp{resolver: f}

	if _, err := y.resolveBin(context.Background()); err == nil {
		t.Fatal("resolveBin err = nil, want failure when ensure fails")
	}
	if f.ensureCalls != 1 {
		t.Errorf("ensureCalls = %d, want 1", f.ensureCalls)
	}
}
