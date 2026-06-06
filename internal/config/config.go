package config

import (
	"os"
	"path/filepath"
)

const appName = "orpheus"

type Paths struct {
	DataDir  string
	CacheDir string
}

// NewPaths resolves and creates the application paths. On macOS/Linux DataDir is
// ~/.config/orpheus; on Windows it is %AppData%/orpheus.
func NewPaths() (*Paths, error) {
	dataRoot, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}

	p := &Paths{
		DataDir:  filepath.Join(dataRoot, appName),
		CacheDir: filepath.Join(cacheRoot, appName),
	}

	for _, dir := range []string{p.DataDir, p.CacheDir} {
		if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
			return nil, mkErr
		}
	}
	return p, nil
}

func (p *Paths) DBPath() string {
	return filepath.Join(p.DataDir, "orpheus.db")
}
