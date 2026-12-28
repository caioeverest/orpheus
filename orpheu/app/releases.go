package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"golang.org/x/mod/semver"
)

const (
	repository    = "github.com/caioeverest/orpheus"
	latestRelease = "https://api.github.com/repos/caioeverest/orpheus/releases/latest"
	maxUpdateSize = 128 << 20
)

type releases struct {
	client *http.Client
}

func (releases) Name() string { return "github" }

func (p releases) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("GitHub returned HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func (p releases) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	resp, err := p.get(ctx, latestRelease)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var release struct {
		Tag               string `json:"tag_name"`
		Draft, Prerelease bool
		Assets            []struct {
			Name, State, Digest string
			Size                int64
		}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&release); err != nil {
		return nil, err
	}
	tag := release.Tag
	current := "v" + req.CurrentVersion
	if release.Draft || release.Prerelease || !semver.IsValid(current) ||
		tag == "" || semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" ||
		semver.Compare(tag, current) <= 0 {
		return nil, nil
	}
	name := "update-" + req.Platform + "-" + req.Arch + ".zip"
	for _, asset := range release.Assets {
		if asset.Name != name || asset.State != "uploaded" {
			continue
		}
		raw, ok := strings.CutPrefix(asset.Digest, "sha256:")
		digest, err := hex.DecodeString(raw)
		if !ok || err != nil || len(digest) != sha256.Size || asset.Size <= 0 || asset.Size > maxUpdateSize {
			return nil, errors.New("invalid update size or SHA-256")
		}
		return &updater.Release{
			Version:      strings.TrimPrefix(tag, "v"),
			Artifact:     updater.Artifact{Filename: name, Size: asset.Size, Platform: req.Platform, Arch: req.Arch},
			Verification: &updater.Verification{DigestAlgo: "sha256", Digest: digest},
		}, nil
	}
	return nil, nil
}

func (p releases) Download(ctx context.Context, rel *updater.Release, dst io.Writer, _ func(int64, int64)) error {
	url := "https://" + repository + "/releases/download/v" + rel.Version + "/" + rel.Artifact.Filename
	resp, err := p.get(ctx, url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	size := rel.Artifact.Size
	n, err := io.Copy(dst, io.LimitReader(resp.Body, size+1))
	if err != nil {
		return err
	}
	if n != size {
		return errors.New("unexpected update size")
	}
	return nil
}
