package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultAppEnv          = "development"
	defaultHTTPAddr        = ":8080"
	defaultLogLevel        = "info"
	defaultShutdownTimeout = 10 * time.Second
)

// Config holds runtime configuration for the API service.
type Config struct {
	AppEnv              string
	HTTPAddr            string
	DatabaseURL         string
	DatabaseURLUnpooled string
	LogLevel            string
	ShutdownTimeout     time.Duration
}

// Load reads .env.local/.env (if present) and returns Config from environment variables.
func Load() Config {
	// Existing shell/host env vars take precedence; ignore missing files.
	_ = godotenv.Load(".env.local")
	_ = godotenv.Load()

	return Config{
		AppEnv:              getEnv("APP_ENV", defaultAppEnv),
		HTTPAddr:            getEnv("HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		DatabaseURLUnpooled: os.Getenv("DATABASE_URL_UNPOOLED"),
		LogLevel:            getEnv("LOG_LEVEL", defaultLogLevel),
		ShutdownTimeout:     defaultShutdownTimeout,
	}
}

// MigrationDatabaseURL returns the direct (unpooled) URL when set, falling back to DatabaseURL.
func (c Config) MigrationDatabaseURL() string {
	if c.DatabaseURLUnpooled != "" {
		return c.DatabaseURLUnpooled
	}
	return c.DatabaseURL
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
