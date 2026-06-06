package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNewPathsCreatesDirs(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	p, err := NewPaths()
	if err != nil {
		t.Fatalf("NewPaths: %v", err)
	}
	if !strings.HasSuffix(p.DataDir, appName) {
		t.Errorf("DataDir = %q, want suffix %q", p.DataDir, appName)
	}
	if got, want := filepath.Base(p.DBPath()), "orpheus.db"; got != want {
		t.Errorf("DBPath base = %q, want %q", got, want)
	}
}
