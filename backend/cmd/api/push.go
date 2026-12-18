package main

import (
	"fmt"
	"log/slog"

	"subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/notifications/fcm"
	"subscriptions_analyze/internal/platform/config"
)

// newPushSender выбирает способ отправки push: FCM, если заданы учётные данные сервисного аккаунта
// (FCM_CREDENTIALS_FILE или FCM_CREDENTIALS_JSON), иначе запись в лог - режим разработки без Firebase.
// Неверные учётные данные - ошибка запуска: лучше упасть сразу, чем молча не доставлять уведомления.
func newPushSender(cfg *config.Config, log *slog.Logger) (domain.Sender, error) {
	if !cfg.Push.Configured() {
		log.Warn("FCM не настроен (FCM_CREDENTIALS_FILE / FCM_CREDENTIALS_JSON): push не отправляются, а пишутся в лог",
			"env", cfg.Env)
		return fcm.LogSender{Log: log}, nil
	}
	creds, err := cfg.Push.Credentials()
	if err != nil {
		return nil, err
	}
	client, err := fcm.New(fcm.Config{Credentials: creds, ProjectID: cfg.Push.FCMProjectID})
	if err != nil {
		return nil, fmt.Errorf("init FCM: %w", err)
	}
	log.Info("FCM настроен", "project_id", cfg.Push.FCMProjectID)
	return client, nil
}
