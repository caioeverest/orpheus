package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/caioeverest/orpheus/eurydice/config"
	"github.com/caioeverest/orpheus/eurydice/paths"
	"github.com/caioeverest/orpheus/internal/domain"
)

const ytDlpMaxAge = 7 * 24 * time.Hour

type Resolver struct {
	cacheDir string
	override string
	now      func() time.Time
}

func NewResolver(p *paths.Paths, cfg config.Config, now func() time.Time) *Resolver {
	return &Resolver{cacheDir: p.CacheDir, override: cfg.YtDlpPath, now: now}
}

func (r *Resolver) cachePath(name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(r.cacheDir, name)
}

func (r *Resolver) YtDlp() (string, error) {
	if p := r.override; p != "" {
		return p, nil
	}
	if cached := r.cachePath("yt-dlp"); fileExists(cached) {
		return cached, nil
	}
	if p, err := exec.LookPath("yt-dlp"); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("%w: yt-dlp", domain.ErrToolNotFound)
}

// EnsureBinaries makes sure yt-dlp is available, keeping a fresh copy in the
// cache directory (best-effort) and erroring only when none can be resolved.
func (r *Resolver) EnsureBinaries(ctx context.Context) error {
	_ = r.ensureFreshYtDlp(ctx) // best-effort: tolerate offline if a usable copy exists
	if _, err := r.YtDlp(); err != nil {
		return fmt.Errorf("yt-dlp unavailable: %w", err)
	}
	return nil
}

func (r *Resolver) ensureFreshYtDlp(ctx context.Context) error {
	if r.override != "" {
		return nil
	}
	cached := r.cachePath("yt-dlp")
	if info, err := os.Stat(cached); err == nil {
		if r.now().Sub(info.ModTime()) < ytDlpMaxAge {
			return nil
		}
	}
	return r.downloadYtDlp(ctx)
}

func ytDlpAsset() (string, bool) {
	switch runtime.GOOS {
	case "windows":
		return "yt-dlp.exe", true
	case "darwin":
		return "yt-dlp_macos", true
	case "linux":
		if runtime.GOARCH == "arm64" {
			return "yt-dlp_linux_aarch64", true
		}
		return "yt-dlp_linux", true
	default:
		return "", false
	}
}

func (r *Resolver) downloadYtDlp(ctx context.Context) error {
	asset, ok := ytDlpAsset()
	if !ok {
		return fmt.Errorf("%w: unsupported platform %s", domain.ErrToolNotFound, runtime.GOOS)
	}
	dlURL := "https://github.com/yt-dlp/yt-dlp/releases/latest/download/" + asset

	dest := r.cachePath("yt-dlp")
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download yt-dlp: status %d", resp.StatusCode)
	}

	tmp := dest + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
