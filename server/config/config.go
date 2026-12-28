// Package config loads typed configuration for the headless cloud
// server from the environment, with godotenv support for local development.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

const defaultPublicURL = "https://eurydice.everest.codes"

type Config struct {
	Port          int    `env:"PORT" envDefault:"8080"`
	DatabaseURL   string `env:"DATABASE_URL"`
	YtDlpPath     string `env:"ORPHEUS_YTDLP"`
	PublicURL     string `env:"ORPHEUS_PUBLIC_URL"`
	HadesHost     string `env:"ORPHEUS_HADES_HOST"`
	SetupPassword string `env:"ORPHEUS_SETUP_PASSWORD"`
	GuestHost     string
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

// Load gives the process environment priority over .env.<ENV>, .env.local and .env.
func Load() (Config, error) {
	for _, f := range envFileCandidates() {
		if _, err := os.Stat(f); err != nil {
			continue
		}
		_ = godotenv.Load(f)
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("parsing server config: %w", err)
	}

	if cfg.PublicURL == "" {
		cfg.PublicURL = defaultPublicURL
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")
	if cfg.HadesHost != "" {
		guest, err := url.Parse(cfg.PublicURL)
		if err != nil || guest.Scheme != "https" || guest.Hostname() == "" || guest.User != nil ||
			guest.Path != "" || guest.RawQuery != "" || guest.Fragment != "" {
			return Config{}, fmt.Errorf("ORPHEUS_PUBLIC_URL must be an HTTPS origin for split hosting")
		}
		cfg.GuestHost = strings.ToLower(guest.Hostname())
		cfg.HadesHost = strings.ToLower(cfg.HadesHost)
		if cfg.HadesHost == cfg.GuestHost || strings.ContainsAny(cfg.HadesHost, " /:@?#") {
			return Config{}, fmt.Errorf("ORPHEUS_HADES_HOST must be a separate hostname")
		}
	}

	return cfg, nil
}

func envFileCandidates() []string {
	var files []string
	if e := strings.TrimSpace(os.Getenv("ENV")); e != "" {
		files = append(files, ".env."+e)
	}
	return append(files, ".env.local", ".env")
}
