// Package config loads the server configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port          string
	DatabaseURL   string
	AdminPassword string
	AuthSecret    []byte
	CORSOrigins   []string
	AppBaseURL    string
	SMTPHost      string
	SMTPPort      int
	SMTPFrom      string
	Seed          bool
}

// Load reads the config from the environment and fails fast on missing or invalid values.
func Load() (Config, error) {
	cfg := Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		AuthSecret:    []byte(os.Getenv("AUTH_SECRET")),
		CORSOrigins:   splitList(getenv("CORS_ORIGINS", "http://localhost:3000")),
		AppBaseURL:    strings.TrimRight(getenv("APP_BASE_URL", "http://localhost:3000"), "/"),
		SMTPHost:      getenv("SMTP_HOST", "localhost"),
		SMTPFrom:      getenv("SMTP_FROM", "Seats <no-reply@seats.local>"),
	}

	var errs []error
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if cfg.AdminPassword == "" {
		errs = append(errs, errors.New("ADMIN_PASSWORD is required"))
	}
	if len(cfg.AuthSecret) < 32 {
		errs = append(errs, errors.New("AUTH_SECRET must be at least 32 bytes"))
	}

	port, err := strconv.Atoi(getenv("SMTP_PORT", "1025"))
	if err != nil {
		errs = append(errs, fmt.Errorf("SMTP_PORT: %w", err))
	}
	cfg.SMTPPort = port

	seed, err := strconv.ParseBool(getenv("SEED", "false"))
	if err != nil {
		errs = append(errs, fmt.Errorf("SEED: %w", err))
	}
	cfg.Seed = seed

	return cfg, errors.Join(errs...)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
