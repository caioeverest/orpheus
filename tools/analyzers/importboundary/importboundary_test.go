package importboundary

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestImportBoundary(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, module+"/internal/domain", module+"/eurydice/usecase")
}

func TestLayerDirection(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		blocked  bool
	}{
		{module, "cmd", false},
		{"cmd", "eurydice/app", false},
		{"eurydice/app", "cmd/server", true},
		{"eurydice/handlers", "internal/buildinfo", false},
		{"eurydice/handlers", "internal/app", true},
		{"eurydice/handlers", "internal/embed", true},
		{"internal/app", "eurydice/handlers", true},
		{"eurydice/usecase", "eurydice/auth", false},
		{"eurydice/usecase", "eurydice/authprovider", true},
	} {
		if got := forbidden(tc.from, "app.go", module+"/"+tc.to); got != tc.blocked {
			t.Errorf("%s importing %s: blocked = %t, want %t", tc.from, tc.to, got, tc.blocked)
		}
	}
}
