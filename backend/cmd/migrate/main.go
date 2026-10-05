// Команда migrate - скрипт инициализации БД и управления миграциями.
//
//	go run ./cmd/migrate init      # создать БД (если нет) + применить миграции
//	go run ./cmd/migrate up        # применить миграции
//	go run ./cmd/migrate down      # откатить последнюю миграцию
//	go run ./cmd/migrate status    # показать состояние
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"subscriptions_analyze/internal/config"
	"subscriptions_analyze/internal/database"
)

func main() {
	cfgPath := flag.String("config", os.Getenv("CONFIG_PATH"), "путь к YAML-конфигу (необязательно)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: migrate [-config path] <init|up|down|status>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(flag.Arg(0), *cfgPath); err != nil {
		slog.Error("migrate failed", "error", err)
		os.Exit(1)
	}
}

func run(cmd, cfgPath string) error {
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cmd == "init" {
		created, err := database.EnsureDatabase(ctx, cfg.Database)
		if err != nil {
			return err
		}
		if created {
			slog.Info("database created", "name", cfg.Database.Name)
		} else {
			slog.Info("database already exists", "name", cfg.Database.Name)
		}
	}

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	m := database.NewMigrator(pool)
	switch cmd {
	case "init", "up":
		err = m.Up(ctx)
	case "down":
		err = m.Down(ctx)
	case "status":
		err = m.Status(ctx)
	default:
		return fmt.Errorf("unknown command %q (want init|up|down|status)", cmd)
	}
	if err != nil {
		return err
	}
	slog.Info("done", "command", cmd)
	return nil
}
