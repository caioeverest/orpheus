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

var karaokeKeywords = []string{
	"karaoke", "instrumental", "sing along", "sing-along", "singalong",
	"lyrics", "backing track", "minus one", "playback",
}

// A duration outside the sane window halves the score to discourage loops and snippets.
func karaokeScore(title, description string, duration time.Duration) (float64, bool) {
	hay := strings.ToLower(title + " " + description)
	var hits float64
	for _, kw := range karaokeKeywords {
		if strings.Contains(hay, kw) {
			hits++
		}
	}
	score := hits * 0.5
	if score > 1 {
		score = 1
	}
	if duration > 0 && (duration < karaokeMinDuration || duration > karaokeMaxDuration) {
		score *= 0.5
	}
	return score, score >= karaokeThreshold
}
