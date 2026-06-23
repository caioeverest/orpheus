// Package serverconfig loads typed configuration for the headless cloud
// server from the environment, with godotenv support for local development.
package serverconfig

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

const defaultPublicURL = "https://orpheus.everest.codes"

type Config struct {
	Port        int    `env:"PORT" envDefault:"8080"`
	DatabaseURL string `env:"DATABASE_URL"`
	HostKey     string `env:"ORPHEUS_HOST_KEY"`
	PublicURL   string `env:"ORPHEUS_PUBLIC_URL" envDefault:"https://orpheus.everest.codes"`
	VAPIDPublic string `env:"ORPHEUS_VAPID_PUBLIC"`
	VAPIDKey    string `env:"ORPHEUS_VAPID_PRIVATE"`
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

// Load reads configuration from the environment. Before parsing it
// best-effort-loads dotenv files (real shell env always wins): when $ENV
// is set, `.env.<ENV>` is consulted first, then `.env.local`, then `.env`.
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

	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		port, perr := strconv.Atoi(p)
		if perr != nil {
			return Config{}, fmt.Errorf("parsing PORT=%q: %w", p, perr)
		}
		cfg.Port = port
	}

	if cfg.PublicURL == "" {
		cfg.PublicURL = defaultPublicURL
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")

	return cfg, nil
}

func envFileCandidates() []string {
	var files []string
	if e := strings.TrimSpace(os.Getenv("ENV")); e != "" {
		files = append(files, ".env."+e)
	}
	return append(files, ".env.local", ".env")
}
