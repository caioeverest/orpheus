package metadata

import (
	"testing"
	"time"
)

func TestYear(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"2014-09-22T07:00:00Z": "2014",
		"1999":                 "1999",
		"":                     "",
		"abcd-01":              "",
	}
	for in, want := range cases {
		if got := year(in); got != want {
			t.Errorf("year(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHighResArtwork(t *testing.T) {
	t.Parallel()
	in := "https://is1.mzstatic.com/image/thumb/abc/100x100bb.jpg"
	want := "https://is1.mzstatic.com/image/thumb/abc/600x600bb.jpg"
	if got := highResArtwork(in); got != want {
		t.Errorf("highResArtwork = %q, want %q", got, want)
	}
	if got := highResArtwork(""); got != "" {
		t.Errorf("highResArtwork(empty) = %q, want empty", got)
	}
}

func TestNormalize(t *testing.T) {
	t.Parallel()
	if got := normalize("  Song Name (Official Video) "); got != "song name" {
		t.Errorf("normalize = %q, want %q", got, "song name")
	}
}

func TestBestMatchPrefersDuration(t *testing.T) {
	t.Parallel()
	results := []itunesResult{
		{TrackName: "Song", ArtistName: "A", TrackTimeMillis: 100_000, Kind: "song"},
		{TrackName: "Song", ArtistName: "B", TrackTimeMillis: 200_000, Kind: "song"},
	}
	want := 200 * time.Second
	got := bestMatch(results, "Song", want)
	if got == nil || got.ArtistName != "B" {
		t.Fatalf("bestMatch picked %+v, want artist B", got)
	}
}

func TestBestMatchFiltersNonSongs(t *testing.T) {
	t.Parallel()
	results := []itunesResult{
		{TrackName: "X", Kind: "feature-movie", TrackTimeMillis: 100},
	}
	if got := bestMatch(results, "X", time.Second); got != nil {
		t.Fatalf("bestMatch returned a non-song match: %+v", got)
	}
}
