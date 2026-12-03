package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Esa006/taskflow-engine/internal/jobs/repository"
	"github.com/Esa006/taskflow-engine/internal/jobs/service"
	"github.com/Esa006/taskflow-engine/internal/platform/config"
	"github.com/Esa006/taskflow-engine/internal/platform/database"
	"github.com/Esa006/taskflow-engine/internal/platform/logger"
	httptransport "github.com/Esa006/taskflow-engine/internal/transport/http"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, cfg.AppEnv)

	if err := run(cfg, log); err != nil {
		log.Error("api server exited with error", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, 30*time.Second)
	defer cancelStartup()

	if err := database.RunMigrations(startupCtx, cfg.MigrationDatabaseURL()); err != nil {
		return err
	}

	pool, err := database.NewPool(startupCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	var pgVersion string
	if err := pool.QueryRow(startupCtx, "SELECT version()").Scan(&pgVersion); err != nil {
		return err
	}
	log.Info("connected to Lakebase Postgres", "version", pgVersion)

	jobRepo := repository.NewPostgres(pool)
	jobSvc := service.New(jobRepo)
	router := httptransport.NewRouter(log, jobSvc, pool)
	srv := httptransport.NewServer(cfg.HTTPAddr, router)

	errCh := make(chan error, 1)
	go func() {
		log.Info("taskflow-engine api starting", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutdown signal received, stopping api server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	log.Info("taskflow-engine api stopped cleanly")
	return nil
}
