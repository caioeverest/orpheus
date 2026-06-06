package usecase

import (
	"testing"

	"github.com/caioeverest/orpheus/internal/domain"
)

func TestWithKaraoke(t *testing.T) {
	cases := map[string]string{
		"wicked game":   "wicked game karaoke",
		"  espelho  ":   "espelho karaoke",
		"hello KARAOKE": "hello KARAOKE",
		"karaoke night": "karaoke night",
	}
	for in, want := range cases {
		if got := withKaraoke(in); got != want {
			t.Errorf("withKaraoke(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCandidatePriority(t *testing.T) {
	karaokeLyrics := domain.VideoCandidate{Title: "Song (Karaoke with Lyrics)"}
	karaoke := domain.VideoCandidate{Title: "Song Karaoke Version"}
	plain := domain.VideoCandidate{Title: "Song Official Video"}

	if candidatePriority(karaokeLyrics) <= candidatePriority(karaoke) {
		t.Errorf("karaoke+lyrics should outrank karaoke-only")
	}
	if candidatePriority(karaoke) <= candidatePriority(plain) {
		t.Errorf("karaoke should outrank a plain result")
	}
	if got := candidatePriority(plain); got != 0 {
		t.Errorf("plain priority = %d, want 0", got)
	}
}
