package tools

import (
	"strings"
	"time"
)

const (
	karaokeMinDuration = time.Minute
	karaokeMaxDuration = 12 * time.Minute
	// karaokeThreshold is the minimum score for a candidate to be flagged karaoke.
	karaokeThreshold = 0.5
)

// A duration outside the sane window halves the score to discourage loops and snippets.
func karaokeScore(title, description string, duration time.Duration) (float64, bool) {
	keywords := [...]string{
		"karaoke", "instrumental", "sing along", "sing-along", "singalong",
		"lyrics", "backing track", "minus one", "playback",
	}
	hay := strings.ToLower(title + " " + description)
	var hits float64
	for _, kw := range keywords {
		if strings.Contains(hay, kw) {
			hits++
		}
	}
	score := min(hits*0.5, 1)
	if duration > 0 && (duration < karaokeMinDuration || duration > karaokeMaxDuration) {
		score *= 0.5
	}
	return score, score >= karaokeThreshold
}
