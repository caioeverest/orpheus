package buildinfo

import (
	"regexp"
	"testing"
)

func TestNewReportsEmbeddedVersion(t *testing.T) {
	got := New().Version
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(got) {
		t.Fatalf("version = %q, want X.Y.Z from version.txt", got)
	}
}

func TestNewPrefersLinkerOverride(t *testing.T) {
	prev := Version
	t.Cleanup(func() { Version = prev })

	Version = "9.9.9"
	if got := New().Version; got != "9.9.9" {
		t.Fatalf("version = %q, want the -ldflags override", got)
	}
}
