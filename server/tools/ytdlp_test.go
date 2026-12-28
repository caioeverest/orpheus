package tools

import (
	"testing"
	"time"
)

func TestParseSearchCandidates(t *testing.T) {
	t.Parallel()
	out := []byte(`{"id":"aaa","title":"Wicked Game (Karaoke Version)","channel":"Sing King","duration":240,"thumbnail":"https://t/aaa.jpg"}

{"id":"bbb","title":"Wicked Game (Official Video)","uploader":"Chris Isaak","duration":230}
garbage line
{"title":"missing id"}
`)
	got := parseSearchCandidates(out)
	if len(got) != 2 {
		t.Fatalf("got %d candidates, want 2", len(got))
	}

	a := got[0]
	if a.VideoID != "aaa" || a.Channel != "Sing King" {
		t.Errorf("candidate a = %+v", a)
	}
	if a.ThumbnailURL != "https://t/aaa.jpg" {
		t.Errorf("thumbnail = %q, want explicit", a.ThumbnailURL)
	}
	if a.Duration != 240*time.Second {
		t.Errorf("duration = %v, want 4m", a.Duration)
	}
	if !a.IsKaraoke {
		t.Errorf("candidate a should be flagged karaoke: score=%v", a.KaraokeScore)
	}

	b := got[1]
	if b.Channel != "Chris Isaak" {
		t.Errorf("candidate b channel falls back to uploader, got %q", b.Channel)
	}
	if b.ThumbnailURL != "https://i.ytimg.com/vi/bbb/hqdefault.jpg" {
		t.Errorf("candidate b thumbnail should derive from id, got %q", b.ThumbnailURL)
	}
	if b.IsKaraoke {
		t.Errorf("candidate b should not be karaoke: score=%v", b.KaraokeScore)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	t.Parallel()
	if got := firstNonEmpty("", "  ", "x", "y"); got != "x" {
		t.Errorf("firstNonEmpty = %q, want x", got)
	}
	if got := firstNonEmpty("", " "); got != "" {
		t.Errorf("firstNonEmpty(empties) = %q, want empty", got)
	}
}
