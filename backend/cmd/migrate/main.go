// Команда migrate применяет goose-миграции: migrate [-config path] up|down|status
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"subscriptions_analyze/internal/platform/config"
	"subscriptions_analyze/internal/platform/database"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migrate", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfgPath := flag.String("config", os.Getenv("CONFIG_PATH"), "путь к YAML-конфигу (необязательно)")
	flag.Parse()
	cmd := flag.Arg(0)
	if cmd != "up" && cmd != "down" && cmd != "status" {
		return fmt.Errorf("использование: migrate [-config path] up|down|status")
	}

	cfg, err := config.LoadConfig(*cfgPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}
	defer pool.Close()

	m := database.NewMigrator(pool)
	switch cmd {
	case "up":
		return m.Up(ctx)
	case "down":
		return m.Down(ctx)
	default:
		return m.Status(ctx)
	}
}
