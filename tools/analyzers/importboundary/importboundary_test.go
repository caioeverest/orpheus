package importboundary

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestImportBoundary(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, module+"/internal/domain", module+"/server/usecase")
}

func TestLayerDirection(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		blocked  bool
	}{
		{module, "cmd", false},
		{"cmd", "server/app", false},
		{"server/app", "cmd/server", true},
		{"server/handlers", "internal/buildinfo", false},
		{"server/handlers", "orpheu/app", true},
		{"server/handlers", "orpheu/embed", true},
		{"orpheu/app", "server/handlers", true},
		{"orpheu/app", "orpheu/embed", false},
		{"orpheu/app", "eurydice", true},
		{"server/app", "eurydice", false},
		{"server/app", "hades", false},
		{"server/handlers", "hades", true},
		{"internal/buildinfo", "server/config", true},
		{"hades", "server/usecase", false},
		{"hades", "eurydice", true},
		{"eurydice", "hades", true},
		{"server/usecase", "server/auth", false},
		{"server/usecase", "server/authprovider", true},
	} {
		if got := forbidden(tc.from, "app.go", module+"/"+tc.to); got != tc.blocked {
			t.Errorf("%s importing %s: blocked = %t, want %t", tc.from, tc.to, got, tc.blocked)
		}
	}
}
