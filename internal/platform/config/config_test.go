package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_URL_UNPOOLED", "")
	t.Setenv("LOG_LEVEL", "")

	cfg := Load()

	if cfg.AppEnv != "development" {
		t.Fatalf("expected AppEnv development, got %q", cfg.AppEnv)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("expected HTTPAddr :8080, got %q", cfg.HTTPAddr)
	}
	if cfg.DatabaseURL != "" {
		t.Fatalf("expected empty DatabaseURL, got %q", cfg.DatabaseURL)
	}
	if cfg.MigrationDatabaseURL() != "" {
		t.Fatalf("expected empty MigrationDatabaseURL, got %q", cfg.MigrationDatabaseURL())
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("expected LogLevel info, got %q", cfg.LogLevel)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("expected ShutdownTimeout 10s, got %v", cfg.ShutdownTimeout)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "production")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("DATABASE_URL", "postgres://user:pass@ep-pooler.neon.tech/neondb")
	t.Setenv("DATABASE_URL_UNPOOLED", "postgres://user:pass@ep.neon.tech/neondb")
	t.Setenv("LOG_LEVEL", "debug")

	cfg := Load()

	if cfg.AppEnv != "production" {
		t.Fatalf("expected AppEnv production, got %q", cfg.AppEnv)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("expected HTTPAddr :9090, got %q", cfg.HTTPAddr)
	}
	if cfg.DatabaseURL != "postgres://user:pass@ep-pooler.neon.tech/neondb" {
		t.Fatalf("unexpected DatabaseURL %q", cfg.DatabaseURL)
	}
	if cfg.MigrationDatabaseURL() != "postgres://user:pass@ep.neon.tech/neondb" {
		t.Fatalf("unexpected MigrationDatabaseURL %q", cfg.MigrationDatabaseURL())
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("expected LogLevel debug, got %q", cfg.LogLevel)
	}
}
