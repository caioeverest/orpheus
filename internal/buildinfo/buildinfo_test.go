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

func TestInfoString(t *testing.T) {
	if got := (Info{Version: "1.2.3"}).String(); got != "1.2.3" {
		t.Fatalf("String() = %q, want the bare version when Mode is empty", got)
	}
	if got := (Info{Version: "1.2.3", Mode: "production"}).String(); got != "1.2.3 (production)" {
		t.Fatalf("String() = %q, want version plus mode", got)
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
