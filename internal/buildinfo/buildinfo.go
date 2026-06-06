package buildinfo

var Mode string

// Version is the app version string. Set via -ldflags.
var Version = "0.0.0"

type Info struct {
	Mode    string
	Version string
}

func New() Info {
	return Info{Mode: Mode, Version: Version}
}
