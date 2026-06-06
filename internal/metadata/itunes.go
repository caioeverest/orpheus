package metadata

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

const itunesEndpoint = "https://itunes.apple.com/search"

type ITunes struct {
	http *http.Client
}

func NewITunes() *ITunes {
	return &ITunes{http: &http.Client{Timeout: 12 * time.Second}}
}

type itunesResult struct {
	TrackName       string `json:"trackName"`
	ArtistName      string `json:"artistName"`
	CollectionName  string `json:"collectionName"`
	PrimaryGenre    string `json:"primaryGenreName"`
	ReleaseDate     string `json:"releaseDate"`
	TrackTimeMillis int    `json:"trackTimeMillis"`
	ArtworkURL100   string `json:"artworkUrl100"`
	WrapperType     string `json:"wrapperType"`
	Kind            string `json:"kind"`
}

type itunesResponse struct {
	ResultCount int            `json:"resultCount"`
	Results     []itunesResult `json:"results"`
}

func (i *ITunes) Lookup(ctx context.Context, artist, title string, want time.Duration) (domain.TrackMetadata, error) {
	term := strings.TrimSpace(artist + " " + title)
	if term == "" {
		return domain.TrackMetadata{}, nil
	}

	q := url.Values{}
	q.Set("term", term)
	q.Set("entity", "song")
	q.Set("media", "music")
	q.Set("limit", "10")
	reqURL := itunesEndpoint + "?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return domain.TrackMetadata{}, err
	}
	resp, err := i.http.Do(req)
	if err != nil {
		// Network error: treat as a soft miss so search still succeeds.
		return domain.TrackMetadata{}, nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return domain.TrackMetadata{}, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return domain.TrackMetadata{}, nil
	}
	var parsed itunesResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return domain.TrackMetadata{}, nil
	}

	best := bestMatch(parsed.Results, title, want)
	if best == nil {
		return domain.TrackMetadata{}, nil
	}
	return domain.TrackMetadata{
		Title:      best.TrackName,
		Artist:     best.ArtistName,
		Album:      best.CollectionName,
		Genre:      best.PrimaryGenre,
		Year:       year(best.ReleaseDate),
		ArtworkURL: highResArtwork(best.ArtworkURL100),
	}, nil
}

func bestMatch(results []itunesResult, title string, want time.Duration) *itunesResult {
	var best *itunesResult
	bestScore := math.Inf(1)
	wantTitle := normalize(title)

	for idx := range results {
		r := results[idx]
		if r.WrapperType != "" && r.WrapperType != "track" {
			continue
		}
		if r.Kind != "" && r.Kind != "song" {
			continue
		}
		score := 0.0
		if want > 0 && r.TrackTimeMillis > 0 {
			got := time.Duration(r.TrackTimeMillis) * time.Millisecond
			score += math.Abs((got - want).Seconds())
		}
		if wantTitle != "" && normalize(r.TrackName) != wantTitle {
			score += 5 // small penalty for title mismatch
		}
		if score < bestScore {
			bestScore = score
			match := r
			best = &match
		}
	}
	return best
}

func highResArtwork(u string) string {
	if u == "" {
		return ""
	}
	return strings.Replace(u, "100x100bb", "600x600bb", 1)
}

func year(release string) string {
	if len(release) >= 4 {
		if _, err := strconv.Atoi(release[:4]); err == nil {
			return release[:4]
		}
	}
	return ""
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, noise := range []string{"(official video)", "(official audio)", "(lyrics)", "(audio)", "(video)"} {
		s = strings.ReplaceAll(s, noise, "")
	}
	return strings.Join(strings.Fields(s), " ")
}
