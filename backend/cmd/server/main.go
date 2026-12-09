package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ha-three-tier-aws/backend/internal/config"
	"github.com/ha-three-tier-aws/backend/internal/database"
	"github.com/ha-three-tier-aws/backend/internal/handler"
	"github.com/ha-three-tier-aws/backend/internal/repository"
	"github.com/ha-three-tier-aws/backend/internal/server"
	"github.com/ha-three-tier-aws/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	logger = logger.With(
		slog.String("instance_id", cfg.InstanceID),
		slog.String("app_env", cfg.AppEnv),
	)

	logger.Info("configuration loaded",
		slog.String("env_file", cfg.EnvFile),
		slog.Bool("using_database_url", cfg.DB.URL != ""),
		slog.String("db_host", cfg.DB.Host),
		slog.Int("db_port", cfg.DB.Port),
		slog.String("db_user", cfg.DB.User),
		slog.String("db_name", cfg.DB.Name),
		slog.String("db_sslmode", cfg.DB.SSLMode),
	)

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), cfg.DB.ConnectTimeout*2)
	pool, err := database.NewPool(startupCtx, cfg.DB)
	cancelStartup()
	if err != nil {
		logger.Error("failed to initialize PostgreSQL connection pool", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	logger.Info("connected to PostgreSQL",
		slog.String("db_host", cfg.DB.Host),
		slog.Int("db_port", cfg.DB.Port),
		slog.String("db_name", cfg.DB.Name),
		slog.Int("max_conns", int(cfg.DB.MaxConns)),
	)

	if cfg.AutoMigrate {
		migrateCtx, cancelMigrate := context.WithTimeout(context.Background(), cfg.DB.ConnectTimeout*3)
		err := database.RunMigrations(migrateCtx, pool, logger)
		cancelMigrate()
		if err != nil {
			logger.Error("failed to apply database migrations", slog.Any("error", err))
			os.Exit(1)
		}
	}

	// Wire layered dependencies (Repository -> Service -> Handler).
	itemRepo := repository.NewPostgresItemRepository(pool)
	itemSvc := service.NewItemService(itemRepo)
	itemHandler := handler.NewItemHandler(itemSvc, logger, cfg.InstanceID)
	healthHandler := handler.NewHealthHandler(pool, cfg.InstanceID)

	router := server.NewRouter(cfg, logger, healthHandler, itemHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Listen for OS termination signals (Ctrl+C / SIGTERM from orchestrator).
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	serverErrCh := make(chan error, 1)
	go func() {
		logger.Info("starting HTTP server", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	select {
	case err := <-serverErrCh:
		if err != nil {
			logger.Error("HTTP server exited with error", slog.Any("error", err))
			os.Exit(1)
		}
	case <-signalCtx.Done():
		logger.Info("shutdown signal received; draining in-flight requests",
			slog.Duration("timeout", cfg.ShutdownTimeout),
		)
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful server shutdown failed", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("HTTP server stopped cleanly")
}
