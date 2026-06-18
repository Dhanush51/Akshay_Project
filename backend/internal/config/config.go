// Package config centralises all environment-driven settings and validates
// them once at startup, so the rest of the app receives a typed, trusted Config.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the fully-resolved application configuration.
type Config struct {
	Env  string // "development" | "release"
	Port string

	DBDriver string // "postgres" | "sqlite"
	DBDSN    string // resolved connection string / file path

	JWTSecret []byte
	JWTTTL    time.Duration

	AllowedOrigins []string

	// PDFOwnerPassword is the principal/admin master password used as the PDF
	// owner password, granting full access to every exported paper.
	PDFOwnerPassword string

	// ChromePath optionally overrides the headless browser executable.
	ChromePath string

	MaxUploadBytes  int64
	RateLimitPerMin int

	SeedAdminPassword string
	SeedTestPassword  string
}

// IsRelease reports production mode.
func (c Config) IsRelease() bool { return c.Env == "release" }

// Load reads configuration from the environment and validates it.
func Load() (Config, error) {
	c := Config{
		Env:               envOr("APP_ENV", deriveEnv()),
		Port:              envOr("PORT", "8080"),
		DBDriver:          strings.ToLower(envOr("DB_DRIVER", "postgres")),
		JWTTTL:            durationOr("JWT_TTL", 24*time.Hour),
		PDFOwnerPassword:  os.Getenv("PDF_OWNER_PASSWORD"),
		ChromePath:        os.Getenv("CHROME_PATH"),
		MaxUploadBytes:    int64(intOr("MAX_UPLOAD_MB", 10)) << 20,
		RateLimitPerMin:   intOr("RATE_LIMIT_PER_MIN", 20),
		SeedAdminPassword: os.Getenv("SEED_ADMIN_PASSWORD"),
		SeedTestPassword:  os.Getenv("SEED_TEST_PASSWORD"),
	}

	// CORS allowlist.
	if v := strings.TrimSpace(os.Getenv("ALLOWED_ORIGIN")); v != "" {
		for _, o := range strings.Split(v, ",") {
			if o = strings.TrimSpace(o); o != "" {
				c.AllowedOrigins = append(c.AllowedOrigins, o)
			}
		}
	}

	if err := c.resolveDB(); err != nil {
		return c, err
	}
	if err := c.resolveJWT(); err != nil {
		return c, err
	}

	// In production, defaults for local-only seed accounts are disabled.
	if !c.IsRelease() {
		if c.SeedAdminPassword == "" {
			c.SeedAdminPassword = "admin123"
		}
		if c.SeedTestPassword == "" {
			c.SeedTestPassword = "Test@12345"
		}
	}
	return c, nil
}

func (c *Config) resolveDB() error {
	switch c.DBDriver {
	case "sqlite":
		c.DBDSN = envOr("DB_PATH", "obe_dev.db")
		return nil
	case "postgres":
		host := os.Getenv("DB_HOST")
		if host == "" {
			if c.IsRelease() {
				return errors.New("DB_HOST is required in release mode")
			}
			// Local-dev defaults only (never used in release).
			c.DBDSN = "host=localhost user=postgres password=postgres dbname=obe_platform port=5432 sslmode=disable TimeZone=UTC"
			return nil
		}
		ssl := envOr("DB_SSLMODE", "require")
		c.DBDSN = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
			host, os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_NAME"), envOr("DB_PORT", "5432"), ssl,
		)
		return nil
	default:
		return fmt.Errorf("unsupported DB_DRIVER %q (use postgres or sqlite)", c.DBDriver)
	}
}

func (c *Config) resolveJWT() error {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		if c.IsRelease() {
			return errors.New("JWT_SECRET is required in release mode")
		}
		secret = "dev_only_change_me_32_chars_minimum!!"
	}
	if len(secret) < 32 && c.IsRelease() {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	c.JWTSecret = []byte(secret)
	return nil
}

func deriveEnv() string {
	if strings.EqualFold(os.Getenv("GIN_MODE"), "release") {
		return "release"
	}
	return "development"
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func intOr(k string, def int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(k))); err == nil && v > 0 {
		return v
	}
	return def
}

func durationOr(k string, def time.Duration) time.Duration {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
