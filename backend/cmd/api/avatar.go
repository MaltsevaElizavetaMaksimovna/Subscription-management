package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"subscriptions_analyze/internal/platform/config"
	"subscriptions_analyze/internal/users/avatar"
)

// newAvatarStore выбирает хранилище аватаров. Для local возвращает ещё и обработчик раздачи файлов (/media);
// для s3 раздачей занимается CDN или сам бакет, обработчик nil.
func newAvatarStore(cfg *config.Config, log *slog.Logger) (avatar.Store, http.Handler, error) {
	a := cfg.Avatar
	switch a.Storage {
	case "s3":
		s, err := avatar.NewS3Store(avatar.S3Config{
			Endpoint: a.S3Endpoint, Region: a.S3Region, Bucket: a.S3Bucket,
			AccessKeyID: a.S3AccessKeyID, SecretAccessKey: a.S3SecretAccessKey,
			PathStyle: a.S3PathStyle, PublicBaseURL: a.PublicBaseURL,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("init S3 avatar storage: %w", err)
		}
		log.Info("аватары: S3-совместимое хранилище", "bucket", a.S3Bucket, "public_url", a.PublicBaseURL)
		return s, nil, nil
	default: // local
		if err := os.MkdirAll(a.LocalDir, 0o755); err != nil {
			return nil, nil, fmt.Errorf("create avatar directory: %w", err)
		}
		s := &avatar.LocalStore{Dir: a.LocalDir, BaseURL: a.EffectivePublicBaseURL(cfg.Server.Port)}
		if cfg.IsProduction() {
			log.Warn("аватары хранятся на локальном диске (AVATAR_STORAGE=local): при нескольких экземплярах " +
				"и перезапусках в контейнере файлы потеряются, используйте AVATAR_STORAGE=s3")
		}
		log.Info("аватары: локальный каталог", "dir", a.LocalDir, "public_url", s.BaseURL)
		return s, s.Handler(), nil
	}
}
