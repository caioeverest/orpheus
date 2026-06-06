package tools

import (
	"testing"
	"time"
)

func TestKaraokeScore(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		title       string
		description string
		duration    time.Duration
		wantKaraoke bool
	}{
		{"karaoke in title", "Wicked Game (Karaoke)", "", 4 * time.Minute, true},
		{"instrumental", "Wicked Game - Instrumental", "", 4 * time.Minute, true},
		{"lyrics + sing along", "Song (Lyrics) Sing Along", "", 3 * time.Minute, true},
		{"plain official video", "Wicked Game (Official Video)", "", 4 * time.Minute, false},
		{"keyword only in description", "Some Song", "full karaoke backing track", 4 * time.Minute, true},
		{"karaoke but too short", "Karaoke", "", 30 * time.Second, false},
		{"karaoke but too long", "Karaoke", "", 30 * time.Minute, false},
		{"karaoke unknown duration", "Karaoke Version", "", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			score, ok := karaokeScore(tc.title, tc.description, tc.duration)
			if ok != tc.wantKaraoke {
				t.Errorf("karaokeScore(%q) ok = %v (score %v), want %v", tc.title, ok, score, tc.wantKaraoke)
			}
			if score < 0 || score > 1 {
				t.Errorf("score out of range [0,1]: %v", score)
			}
		})
	}
}
