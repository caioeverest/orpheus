package serverconfig

import (
	"os"
	"testing"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"ENV", "PORT", "DATABASE_URL", "ORPHEUS_HOST_KEY",
		"ORPHEUS_PUBLIC_URL", "ORPHEUS_VAPID_PUBLIC", "ORPHEUS_VAPID_PRIVATE",
	} {
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
	}
}

func withChdir(t *testing.T, dir string) {
	t.Helper()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })
}

func TestLoad(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantErr bool
		check   func(t *testing.T, c Config)
	}{
		{
			name: "defaults apply when only required vars are unset",
			env:  map[string]string{},
			check: func(t *testing.T, c Config) {
				if c.Port != 8080 {
					t.Errorf("Port = %d, want 8080", c.Port)
				}
				if c.PublicURL != "https://orpheus.everest.codes" {
					t.Errorf("PublicURL = %q, want prod default", c.PublicURL)
				}
				if c.Addr() != ":8080" {
					t.Errorf("Addr = %q, want :8080", c.Addr())
				}
			},
		},
		{
			name: "all values read from env",
			env: map[string]string{
				"PORT":                  "9090",
				"DATABASE_URL":          "postgres://u:p@h:5432/db",
				"ORPHEUS_HOST_KEY":      "secret-host-key",
				"ORPHEUS_PUBLIC_URL":    "https://example.test/",
				"ORPHEUS_VAPID_PUBLIC":  "pub",
				"ORPHEUS_VAPID_PRIVATE": "priv",
			},
			check: func(t *testing.T, c Config) {
				if c.Port != 9090 {
					t.Errorf("Port = %d, want 9090", c.Port)
				}
				if c.DatabaseURL != "postgres://u:p@h:5432/db" {
					t.Errorf("DatabaseURL = %q", c.DatabaseURL)
				}
				if c.HostKey != "secret-host-key" {
					t.Errorf("HostKey = %q", c.HostKey)
				}
				if c.PublicURL != "https://example.test" {
					t.Errorf("PublicURL = %q, want trailing slash trimmed", c.PublicURL)
				}
				if c.VAPIDPublic != "pub" || c.VAPIDKey != "priv" {
					t.Errorf("VAPID = %q/%q", c.VAPIDPublic, c.VAPIDKey)
				}
			},
		},
		{
			name:    "invalid PORT is rejected",
			env:     map[string]string{"PORT": "not-a-number"},
			wantErr: true,
		},
		{
			name: "empty public url falls back to prod default",
			env:  map[string]string{"ORPHEUS_PUBLIC_URL": ""},
			check: func(t *testing.T, c Config) {
				if c.PublicURL != "https://orpheus.everest.codes" {
					t.Errorf("PublicURL = %q, want prod default", c.PublicURL)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withChdir(t, t.TempDir())
			clearEnv(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			cfg, err := Load()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if tc.check != nil {
				tc.check(t, cfg)
			}
		})
	}
}
