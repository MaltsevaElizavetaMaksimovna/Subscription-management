// Package logger создаёт slog-логгер приложения.
package logger

import (
	"log/slog"
	"os"

	"subscriptions_analyze/internal/platform/config"
)

// New возвращает JSON-логгер в production и текстовый в остальных окружениях.
func New(cfg *config.Config) *slog.Logger {
	var lvl slog.Level
	_ = lvl.UnmarshalText([]byte(cfg.Logging.Level))
	opts := &slog.HandlerOptions{Level: lvl}
	if cfg.IsProduction() {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}
