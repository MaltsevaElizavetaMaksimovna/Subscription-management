package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"subscriptions_analyze/internal/auth/memory"
	"subscriptions_analyze/internal/auth/password"
	authrepo "subscriptions_analyze/internal/auth/repository"
	"subscriptions_analyze/internal/auth/token"
	"subscriptions_analyze/internal/auth/usecase"
	cardrepo "subscriptions_analyze/internal/cards/repository"
	carduse "subscriptions_analyze/internal/cards/usecase"
	datagenerator "subscriptions_analyze/internal/core/data_generator"
	detrepo "subscriptions_analyze/internal/detection/repository"
	detuse "subscriptions_analyze/internal/detection/usecase"
	notifrepo "subscriptions_analyze/internal/notifications/repository"
	notifuse "subscriptions_analyze/internal/notifications/usecase"
	"subscriptions_analyze/internal/platform/clock"
	"subscriptions_analyze/internal/platform/config"
	"subscriptions_analyze/internal/platform/database"
	"subscriptions_analyze/internal/platform/logger"
	subrepo "subscriptions_analyze/internal/subscriptions/repository"
	subuse "subscriptions_analyze/internal/subscriptions/usecase"
	txrepo "subscriptions_analyze/internal/transactions/repository"
	txuse "subscriptions_analyze/internal/transactions/usecase"
	httpapi "subscriptions_analyze/internal/transport/http"
	"subscriptions_analyze/internal/users/avatar"
	userrepo "subscriptions_analyze/internal/users/repository"
)

const (
	cleanupInterval = 15 * time.Minute // интервал фоновой очистки refresh_sessions
	dailyJobTick    = 15 * time.Minute // как часто проверять, пора ли запускать ежедневную push-рассылку
	hashQueueWait   = 3 * time.Second  // сколько запрос ждёт слот хеширования
)

// @title           Subscriptions Analyze API
// @version         1.0
// @description     REST API сервиса поиска и учёта регулярных подписок по операциям по картам.
// @description
// @description     **Формат ответов.** Успех: `{"data": ..., "meta": {"request_id": "..."}}`. Ошибка: `{"error": {"code": "...", "message": "...", "details": {...}}, "meta": {...}}`.
// @description     Для VALIDATION_ERROR в `error.details` лежат пары «поле → сообщение». Идентификатор запроса дублируется в заголовке `X-Request-Id`.
// @description
// @description     **Авторизация.** Все методы, кроме `/auth/register`, `/auth/login` и `/auth/refresh`, требуют заголовок `Authorization: Bearer <access_token>`.
// @description     Пользователь определяется только по токену. Access-токен короткоживущий; обновление - `POST /auth/refresh` (refresh-токен одноразовый, при каждом обновлении выдаётся новая пара).
// @description
// @description     **Форматы данных.** Даты - `ГГГГ-ММ-ДД`, время - RFC 3339 (UTC), идентификаторы - UUID. Суммы - числа с точностью до копеек. Номер карты хранится и передаётся только как последние 4 цифры.
// @description
// @description     **Ограничения частоты.** При превышении лимита возвращается 429 RATE_LIMITED, при перегрузке сервиса - 503 SERVICE_BUSY; в обоих случаях есть заголовок `Retry-After` (секунды).
// @BasePath        /api/v1
// @schemes         https http
// @accept          json
// @produce         json
// @tag.name         Auth
// @tag.description  Регистрация, вход, обновление токенов и управление сессиями.
// @tag.name         Users
// @tag.description  Профиль и аватар текущего пользователя.
// @tag.name         Cards
// @tag.description  Банковские карты: добавление, привязка, выбор карты по умолчанию.
// @tag.name         Subscriptions
// @tag.description  Найденные и добавленные вручную подписки, их состояние и история сумм.
// @tag.name         History
// @tag.description  История списаний за месяц для главного экрана.
// @tag.name         Transactions
// @tag.description  Операции по картам.
// @tag.name         Detection
// @tag.description  Запуск и статус поиска подписок.
// @tag.name         Devices
// @tag.description  FCM-токены устройств для push-уведомлений.
// @tag.name         Notifications
// @tag.description  Настройки push-уведомлений.
// @tag.name         Synthetic
// @tag.description  Генерация и сброс тестовых (синтетических) данных.
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Access-токен в формате `Bearer <access_token>`.
func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfgPath := flag.String("config", os.Getenv("CONFIG_PATH"), "путь к YAML-конфигу (необязательно)")
	flag.Parse()

	cfg, err := config.LoadConfig(*cfgPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := cfg.ValidateAuth(); err != nil {
		return fmt.Errorf("auth config: %w", err)
	}

	log := logger.New(cfg)
	slog.SetDefault(log)

	// access-токены
	priv, err := token.ParsePrivateKey(cfg.Auth.JWTPrivateKey)
	if err != nil {
		return fmt.Errorf("AUTH_JWT_PRIVATE_KEY: %w", err)
	}
	pubs, err := token.ParsePublicKeys(cfg.Auth.JWTPublicKeys)
	if err != nil {
		return fmt.Errorf("AUTH_JWT_PUBLIC_KEYS: %w", err)
	}
	tokens, err := token.NewManager(token.Config{
		PrivateKey: priv, KID: cfg.Auth.JWTKID, Issuer: cfg.Auth.JWTIssuer, Audience: cfg.Auth.JWTAudience,
		AccessTTL: cfg.Auth.AccessTTL, PublicKeys: pubs,
	})
	if err != nil {
		return fmt.Errorf("token manager: %w", err)
	}

	// пароли
	concurrency := cfg.Auth.HashConcurrency
	if concurrency == 0 {
		concurrency = runtime.NumCPU()
	}
	hasher, err := password.NewHasher(password.Params{
		MemoryKiB: cfg.Auth.ArgonMemoryKiB, Time: cfg.Auth.ArgonTime, Threads: cfg.Auth.ArgonThreads,
	}, concurrency, hashQueueWait)
	if err != nil {
		return fmt.Errorf("password hasher: %w", err)
	}

	trusted, err := httpapi.ParseCIDRs(cfg.Auth.TrustedProxyCIDRs)
	if err != nil {
		return fmt.Errorf("TRUSTED_PROXY_CIDRS: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}
	defer pool.Close()
	txm := database.NewTxManager(pool)

	// сборка модулей
	clk := clock.System{}
	revoked := memory.NewRevokedStore(clk)
	limiter := memory.NewLimiter(clk)
	sessions := authrepo.NewSessionRepository(txm)

	users := userrepo.NewUserRepository(txm)
	cards := cardrepo.NewCardRepository(txm)
	merchants := txrepo.NewMerchantRepository(txm)
	transactions := txrepo.NewTransactionRepository(txm)

	// синтетические данные: при регистрации выдаём пользователю карты для привязки (см. Deps.OnRegistered)
	generator := &datagenerator.Service{Tx: txm, Cards: cards, Merchants: merchants, Transactions: transactions, Clock: clk}

	svc := usecase.NewService(usecase.Deps{
		Tx: txm, Users: users, Sessions: sessions,
		OnRegistered: generator.Provision,
		Hasher:       hasher, Tokens: tokens, Revoked: revoked, Limiter: limiter, Clock: clk, Log: log,
		Config: usecase.Config{
			AccessTTL: cfg.Auth.AccessTTL, RefreshTTL: cfg.Auth.RefreshTTL, RefreshAbsTTL: cfg.Auth.RefreshAbsTTL,
			ReuseGrace: cfg.Auth.RefreshReuseGrace, MaxSessions: cfg.Auth.MaxSessions,
		},
	})

	subs := subrepo.NewSubscriptionRepository(txm)
	amounts := subrepo.NewAmountHistoryRepository(txm)

	// push-уведомления: настройки, токены устройств, журнал доставки и отправка через FCM
	deviceTokens := notifrepo.NewDeviceTokenRepository(txm)
	pushSettings := notifrepo.NewSettingsRepository(txm)
	deliveries := notifrepo.NewDeliveryRepository(txm)
	sender, err := newPushSender(cfg, log)
	if err != nil {
		return fmt.Errorf("push: %w", err)
	}
	dispatcher := &notifuse.Dispatcher{
		Deliveries: deliveries, Tokens: deviceTokens, Settings: pushSettings, Sender: sender, Clock: clk, Log: log,
	}

	// аватары: хранилище файлов (S3 или локальный каталог) и сервис загрузки
	avatarStore, mediaHandler, err := newAvatarStore(cfg, log)
	if err != nil {
		return err
	}

	// поиск подписок: очередь и воркеры живут в этом процессе
	detection := detuse.NewService(detuse.Deps{
		Tx: txm, Runs: detrepo.NewRunRepository(txm), Transactions: transactions, Cards: cards,
		Merchants: merchants, Subs: subs, Amounts: amounts, Notifier: dispatcher, Clock: clk, Log: log,
	})
	// запуски, оставшиеся активными после прошлого процесса, больше никто не доведёт до конца
	if n, err := detection.RecoverStale(ctx); err != nil {
		return fmt.Errorf("reset stale detection runs: %w", err)
	} else if n > 0 {
		log.Warn("stale detection runs marked as failed", "count", n)
	}

	handler := httpapi.NewRouter(httpapi.Deps{
		Auth:         svc,
		Cards:        &carduse.Service{Tx: txm, Cards: cards, Detection: detection, Log: log},
		Transactions: &txuse.Service{Tx: txm, Transactions: transactions, Merchants: merchants, Cards: cards, Clock: clk},
		Subscriptions: &subuse.Service{Tx: txm, Subs: subs,
			Amounts: amounts, Merchants: merchants, Cards: cards, Clock: clk},
		Detection:     detection,
		Notifications: &notifuse.Service{Tx: txm, Tokens: deviceTokens, Settings: pushSettings},
		Generator:     generator,
		Avatars:       avatar.NewService(users, avatarStore, log, 0),
		Media:         mediaHandler,
		Authn:         &httpapi.Authenticator{Tokens: tokens, Revoked: revoked, Clock: clk, Log: log},
		Limiter:       limiter, Log: log, TrustedProxies: trusted,
		Limits: httpapi.DefaultRateLimits(), RefreshCookie: cfg.Auth.RefreshCookie,
	})

	// фоновая очистка refresh_sessions
	cleaner := &usecase.Cleaner{Tx: txm, Sessions: sessions, Clock: clk, Log: log}
	go cleaner.Run(ctx, cleanupInterval)

	// фоновые воркеры поиска подписок; останавливаются вместе с ctx
	detectionDone := make(chan struct{})
	go func() { detection.Run(ctx); close(detectionDone) }()

	// ежедневная рассылка: скорое и пропущенное списание, окончание пробного периода
	daily := &notifuse.DailyJob{
		Source: subs, Dispatcher: dispatcher, Deliveries: deliveries, Clock: clk, Log: log, Hour: cfg.Push.DailyHourUTC,
	}
	go daily.Run(ctx, dailyJobTick)

	srv := &http.Server{
		Addr: cfg.Server.Addr(), Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("http server started", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	select { // дать воркеру записать «прерван» в запуск, который был в работе
	case <-detectionDone:
	case <-shutdownCtx.Done():
	}
	return err
}
