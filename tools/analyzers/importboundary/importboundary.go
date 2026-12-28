// Package importboundary enforces the dependency direction of Orpheus packages.
package importboundary

import (
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer skips test files so integration tests can exercise real adapters.
var Analyzer = &analysis.Analyzer{
	Name:             "adapterimport",
	Doc:              "check dependency boundaries between the domain, use cases, adapters and commands",
	Run:              run,
	RunDespiteErrors: true,
}

const module = "github.com/caioeverest/orpheus"

func run(pass *analysis.Pass) (any, error) {
	self := strings.TrimPrefix(pass.Pkg.Path(), module+"/")
	for _, file := range pass.Files {
		name := filepath.Base(pass.Fset.PositionFor(file.Pos(), false).Filename)
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err == nil && forbidden(self, name, path) {
				pass.Reportf(imp.Pos(), "adapterimport: %s must not import %q", self, path)
			}
		}
	}
	return nil, nil
}

func forbidden(self, filename, path string) bool {
	dep, local := strings.CutPrefix(path, module+"/")
	if !local {
		if filename == "fx.go" && path == "go.uber.org/fx" {
			return false
		}
		root, _, _ := strings.Cut(path, "/")
		return strings.Contains(root, ".") && (within(self, "internal/domain") || within(self, "server/usecase"))
	}
	switch {
	case within(dep, "cmd"):
		return self != module && !within(self, "cmd")
	case within(self, "internal/domain"):
		return !within(dep, "internal/domain")
	case within(self, "server/usecase"):
		return !within(dep, "internal/domain") && !within(dep, "server/usecase") && dep != "server/auth"
	case within(self, "internal"):
		return !within(dep, "internal")
	case within(self, "orpheu"):
		return !within(dep, "orpheu") && !within(dep, "internal")
	case within(self, "server"):
		return within(dep, "orpheu") || (self != "server/app" && (within(dep, "eurydice") || within(dep, "hades")))
	case within(self, "eurydice"), within(self, "hades"):
		client, _, _ := strings.Cut(self, "/")
		return !within(dep, client) && !within(dep, "internal") && !within(dep, "server")
	}
	return false
}

func within(path, layer string) bool {
	return path == layer || strings.HasPrefix(path, layer+"/")
}
