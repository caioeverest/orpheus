package buildinfo

import (
	_ "embed"
	"strings"
)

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
	return Info{Mode: Mode, Version: version}
}
