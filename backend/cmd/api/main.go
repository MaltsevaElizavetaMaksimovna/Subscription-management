package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"subscriptions_analyze/internal/config"
	"subscriptions_analyze/internal/database"
	"subscriptions_analyze/internal/repository"
)

func main() {
	cfgPath := flag.String("config", os.Getenv("CONFIG_PATH"), "путь к YAML-конфигу (необязательно)")
	flag.Parse()

	cfg, err := config.LoadConfig(*cfgPath)
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	logger := newLogger(cfg)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Error("database connection", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	repos := repository.New(pool)
	txManager := repository.NewTxManager(pool)
	_, _ = repos, txManager

	logger.Info("started", "env", cfg.Env, "addr", cfg.Server.Addr())

	// TODO: server initialization (chi)

	<-ctx.Done() // TODO: graceful shutdown сервера
	logger.Info("shutting down")
}

func newLogger(cfg *config.Config) *slog.Logger {
	var lvl slog.Level
	_ = lvl.UnmarshalText([]byte(cfg.Logging.Level))
	opts := &slog.HandlerOptions{Level: lvl}
	if cfg.IsProduction() {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}
