package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

const (
	defaultSearchLimit = 10
	searchTimeout      = 30 * time.Second
)

type binaryResolver interface {
	YtDlp() (string, error)
	EnsureBinaries(ctx context.Context) error
}

type YtDlp struct {
	resolver binaryResolver
}

func NewYtDlp(resolver *Resolver) *YtDlp {
	return &YtDlp{resolver: resolver}
}

// resolveBin returns the yt-dlp path, self-healing on first use by downloading
// it into the cache when it cannot be resolved from env/cache/PATH. This keeps
// packaged GUI apps working, where the launch PATH omits Homebrew locations.
func (y *YtDlp) resolveBin(ctx context.Context) (string, error) {
	if bin, err := y.resolver.YtDlp(); err == nil {
		return bin, nil
	}
	if err := y.resolver.EnsureBinaries(ctx); err != nil {
		return "", err
	}
	return y.resolver.YtDlp()
}

type ytSearchEntry struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Channel     string  `json:"channel"`
	Uploader    string  `json:"uploader"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Thumbnails  []struct {
		URL string `json:"url"`
	} `json:"thumbnails"`
}

func (y *YtDlp) Search(ctx context.Context, query string, limit int) ([]domain.VideoCandidate, error) {
	if strings.TrimSpace(query) == "" {
		return nil, domain.ErrNoMatch
	}
	if limit <= 0 {
		limit = defaultSearchLimit
	}
	bin, err := y.resolveBin(ctx)
	if err != nil {
		return nil, err
	}

	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, searchTimeout)
		defer cancel()
	}

	spec := fmt.Sprintf("ytsearch%d:%s", limit, query)
	cmd := exec.CommandContext(ctx, bin, spec,
		"--flat-playlist", "--dump-json", "--no-warnings", "--socket-timeout", "30")
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("yt-dlp search: %w", err)
	}
	return parseSearchCandidates(out), nil
}

func parseSearchCandidates(out []byte) []domain.VideoCandidate {
	var candidates []domain.VideoCandidate
	for _, line := range bytes.Split(out, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var e ytSearchEntry
		if err := json.Unmarshal(line, &e); err != nil || e.ID == "" {
			continue
		}
		c := domain.VideoCandidate{
			VideoID:      e.ID,
			Title:        e.Title,
			Channel:      firstNonEmpty(e.Channel, e.Uploader),
			ThumbnailURL: thumbnailURL(e),
			Duration:     time.Duration(e.Duration) * time.Second,
		}
		c.KaraokeScore, c.IsKaraoke = karaokeScore(e.Title, e.Description, c.Duration)
		candidates = append(candidates, c)
	}
	return candidates
}

func thumbnailURL(e ytSearchEntry) string {
	if e.Thumbnail != "" {
		return e.Thumbnail
	}
	if n := len(e.Thumbnails); n > 0 {
		return e.Thumbnails[n-1].URL
	}
	if e.ID != "" {
		return "https://i.ytimg.com/vi/" + e.ID + "/hqdefault.jpg"
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
