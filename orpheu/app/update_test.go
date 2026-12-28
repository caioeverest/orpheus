package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (fn releaseTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func response(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}
}

const metadata = `{"tag_name":"v0.10.0","assets":[{"name":"update-linux-amd64.zip","state":"uploaded","size":%d,"digest":"sha256:%x"}]}`

func TestCheckRelease(t *testing.T) {
	valid := fmt.Sprintf(metadata, 12, sha256.Sum256(nil))
	for _, tt := range []struct {
		name, from, to string
		invalid        bool
	}{
		{"current", "v0.10.0", "v0.9.0", false},
		{"older", "v0.10.0", "v0.8.9", false},
		{"invalid tag", "v0.10.0", "v2/other", false},
		{"draft", "{", `{"draft":true,`, false},
		{"prerelease", "{", `{"prerelease":true,`, false},
		{"candidate", "v0.10.0", "v0.10.0-rc.1", false},
		{"wrong platform", "linux", "darwin", false},
		{"wrong arch", "amd64", "arm64", false},
		{"not uploaded", "uploaded", "new", false},
		{"wrong digest", "sha256:", "md5:", true},
		{"missing hash", "digest", "other", true},
		{"invalid hash", "sha256:", "sha256:zz", true},
		{"too large", `"size":12`, `"size":999999999`, true},
		{"empty", `"size":12`, `"size":0`, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			provider := releases{&http.Client{Transport: releaseTransport(func(*http.Request) (*http.Response, error) {
				return response(strings.Replace(valid, tt.from, tt.to, 1)), nil
			})}}
			rel, err := provider.Check(t.Context(), updater.CheckRequest{CurrentVersion: "0.9.0", Platform: "linux", Arch: "amd64"})
			if rel != nil || (err != nil) != tt.invalid {
				t.Fatalf("unexpected release %v, err %v", rel, err)
			}
		})
	}
}

type testHost struct{ updater.Host }

func (testHost) Emit(string, ...any) bool { return false }

func TestUpdateDownload(t *testing.T) {
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	file, err := z.Create("orpheus")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(file, "not an executable"); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	original := archive.String()
	changedTimestamp := bytes.Clone(archive.Bytes())
	changedTimestamp[10] ^= 1
	if _, err := zip.NewReader(bytes.NewReader(changedTimestamp), int64(len(changedTimestamp))); err != nil {
		t.Fatal(err)
	}

	var requests []string
	asset := original
	provider := releases{&http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.URL.String())
		switch r.URL.String() {
		case latestRelease:
			return response(fmt.Sprintf(metadata, len(original), sha256.Sum256(archive.Bytes()))), nil
		case "https://github.com/caioeverest/orpheus/releases/download/v0.10.0/update-linux-amd64.zip":
			return response(asset), nil
		}
		return nil, fmt.Errorf("unexpected request %s", r.URL)
	})}}
	engine := updater.New(testHost{})
	if err := engine.Init(updater.Config{CurrentVersion: "0.9.0", Platform: "linux", Arch: "amd64", Providers: []updater.Provider{provider}}); err != nil {
		t.Fatal(err)
	}
	defer engine.StopPeriodicCheck()
	a := &App{updates: &desktopUpdate{engine: engine, checked: make(chan struct{})}}
	ctx := t.Context()
	go a.updates.check(ctx)
	for range 2 {
		if v := a.AvailableUpdate(ctx); v != "0.10.0" {
			t.Fatalf("unexpected update %q", v)
		}
	}
	if len(requests) != 1 {
		t.Fatal("download started without user consent")
	}
	for _, payload := range []string{original[:8], original + "extra", string(changedTimestamp)} {
		asset = payload
		if err := a.InstallUpdate(ctx); err == nil || engine.DownloadedPath() != "" {
			t.Fatal("damaged update accepted")
		}
	}
	asset = original
	if err := a.InstallUpdate(ctx); err == nil {
		t.Fatal("invalid executable accepted")
	}
	if engine.DownloadedPath() == "" {
		t.Fatal("valid ZIP was not staged")
	}
	if _, err := os.Stat(engine.DownloadedPath()); err != nil {
		t.Fatal(err)
	}
}

func TestNoPendingUpdate(t *testing.T) {
	a := &App{}
	if a.AvailableUpdate(t.Context()) != "" || a.InstallUpdate(t.Context()) == nil {
		t.Fatal("unexpected update")
	}
	a.updates = &desktopUpdate{checked: make(chan struct{})}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if a.AvailableUpdate(ctx) != "" {
		t.Fatal("cancelled check returned an update")
	}
}
