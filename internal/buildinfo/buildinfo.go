package buildinfo

import (
	_ "embed"
	"fmt"
	"strings"
)

// Mode can be set with -ldflags -X.
var Mode string

//go:embed version.txt
var versionFile string

// Version is the release version, overridden by -ldflags for server builds.
var Version string

type Info struct {
	Mode    string
	Version string
}

func New() Info {
	version := Version
	if version == "" {
		version = strings.TrimSpace(versionFile)
	}
	mode := Mode
	if mode == "" {
		mode = defaultMode
	}
	return Info{Mode: mode, Version: version}
}

func (i Info) String() string {
	if i.Mode == "" {
		return i.Version
	}
	return fmt.Sprintf("%s (%s)", i.Version, i.Mode)
}
