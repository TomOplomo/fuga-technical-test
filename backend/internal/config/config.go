package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds every setting of the application. It is read once at startup
// from environment variables (see .env.example) and never changes afterwards.
type Config struct {
	AppEnv   string // "development" or "production"
	LogLevel string
	Port     string

	DB  DBConfig
	JWT JWTConfig

	// Interview reports. Without a key the app runs, only report generation is off.
	GeminiAPIKey string
	GeminiModel  string

	// Shared password of the demo accounts. Empty (development only) turns the check off.
	DemoPassword string

	// Browser origins allowed by CORS (e.g. "http://localhost:5173").
	AllowedOrigins []string
}

// DBConfig holds the PostgreSQL connection settings.
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// JWTConfig holds the token settings.
type JWTConfig struct {
	Secret    []byte
	Issuer    string
	Audience  string
	AccessTTL time.Duration
}

// minJWTSecretBytes is the minimum length of JWT_SECRET (256 bits).
const (
	minJWTSecretBytes    = 32
	minDemoPasswordBytes = 12
)

// IsProduction is true for every environment except "development".
// The secure behaviour is therefore the default: a missing or misspelled
// APP_ENV never turns protections off.
func (c *Config) IsProduction() bool {
	return c.AppEnv != "development"
}

// Load reads the configuration from the environment and checks it.
// It returns every problem found at once, so a broken .env is fixed in one go.
func Load() (*Config, error) {
	var errs []error

	appEnv := getEnv("APP_ENV", "production")
	if appEnv != "development" && appEnv != "production" {
		errs = append(errs, fmt.Errorf("APP_ENV must be \"development\" or \"production\", got %q", appEnv))
	}

	cfg := &Config{
		AppEnv:   appEnv,
		LogLevel: getEnv("LOG_LEVEL", "info"),
		// PORT is set by hosts such as Render; API_PORT is the local setting.
		Port:           getEnv("PORT", getEnv("API_PORT", "8080")),
		AllowedOrigins: splitList(os.Getenv("ALLOWED_ORIGINS")),
		GeminiAPIKey:   getEnv("GEMINI_API_KEY", ""),
		GeminiModel:    getEnv("GEMINI_MODEL", "gemini-3.5-flash-lite"),
		DemoPassword:   os.Getenv("DEMO_PASSWORD"),
	}

	if p, err := strconv.Atoi(cfg.Port); err != nil || p < 1 || p > 65535 {
		errs = append(errs, fmt.Errorf("API_PORT must be a port number, got %q", cfg.Port))
	}

	// Database
	defaultSSLMode := "require"
	if appEnv == "development" {
		defaultSSLMode = "disable"
	}
	cfg.DB = DBConfig{
		Host:     os.Getenv("DB_HOST"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
		SSLMode:  getEnv("DB_SSLMODE", defaultSSLMode),
	}
	for _, v := range []struct{ name, value string }{
		{"DB_HOST", cfg.DB.Host},
		{"DB_USER", cfg.DB.User},
		{"DB_PASSWORD", cfg.DB.Password},
		{"DB_NAME", cfg.DB.Name},
	} {
		if v.value == "" {
			errs = append(errs, fmt.Errorf("%s is required", v.name))
		}
	}
	switch cfg.DB.SSLMode {
	case "disable", "require", "verify-ca", "verify-full":
	default:
		errs = append(errs, fmt.Errorf("DB_SSLMODE must be disable, require, verify-ca or verify-full, got %q", cfg.DB.SSLMode))
	}

	// Long enough that guessing it is hopeless: there is no login rate limit.
	if cfg.IsProduction() && len(cfg.DemoPassword) < minDemoPasswordBytes {
		errs = append(errs, fmt.Errorf("DEMO_PASSWORD must be at least %d characters in production", minDemoPasswordBytes))
	}

	// JWT
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < minJWTSecretBytes {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be at least %d characters (generate one with: openssl rand -hex 32)", minJWTSecretBytes))
	}
	// No refresh token: one long-lived access token per demo login.
	accessTTL, err := time.ParseDuration(getEnv("ACCESS_TOKEN_TTL", "24h"))
	if err != nil || accessTTL <= 0 {
		errs = append(errs, errors.New("ACCESS_TOKEN_TTL must be a positive duration such as 24h"))
	}
	cfg.JWT = JWTConfig{
		Secret:    []byte(secret),
		Issuer:    getEnv("JWT_ISSUER", "fuga-backend"),
		Audience:  getEnv("JWT_AUDIENCE", "fuga-backend-api"),
		AccessTTL: accessTTL,
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return cfg, nil
}

// getEnv returns the variable, or fallback when it is unset or empty.
func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// splitList splits a comma-separated variable, ignoring blanks and quotes.
func splitList(raw string) []string {
	var out []string
	for _, item := range strings.Split(raw, ",") {
		item = strings.Trim(strings.TrimSpace(item), `"'`)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
