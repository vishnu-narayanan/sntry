package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	AuthToken string
	URL       string
	Org       string
}

// Load reads auth config from ~/.sentryclirc and env vars.
// Priority: flag > env > .sentryclirc
func Load() (*Config, error) {
	cfg := &Config{
		URL: "https://sentry.io",
	}

	// Read .sentryclirc
	home, err := os.UserHomeDir()
	if err == nil {
		rcPath := filepath.Join(home, ".sentryclirc")
		if f, err := os.Open(rcPath); err == nil {
			defer f.Close()
			section := ""
			scanner := bufio.NewScanner(f)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
					continue
				}
				if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
					section = strings.ToLower(line[1 : len(line)-1])
					continue
				}
				parts := strings.SplitN(line, "=", 2)
				if len(parts) != 2 {
					continue
				}
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1])
				switch section {
				case "auth":
					if key == "token" {
						cfg.AuthToken = val
					}
				case "defaults":
					switch key {
					case "url":
						cfg.URL = val
					case "org":
						cfg.Org = val
					}
				}
			}
		}
	}

	// Env vars override .sentryclirc
	if v := os.Getenv("SENTRY_AUTH_TOKEN"); v != "" {
		cfg.AuthToken = v
	}
	if v := os.Getenv("SENTRY_URL"); v != "" {
		cfg.URL = v
	}
	if v := os.Getenv("SENTRY_ORG"); v != "" {
		cfg.Org = v
	}

	if cfg.AuthToken == "" {
		return nil, fmt.Errorf("no auth token found. Set SENTRY_AUTH_TOKEN or configure ~/.sentryclirc")
	}

	// Ensure URL doesn't have trailing slash
	cfg.URL = strings.TrimRight(cfg.URL, "/")

	return cfg, nil
}
