// Package config читает конфигурацию из YAML (необязательно) и переменных окружения.
// Приоритет: переменные окружения > YAML > значения по умолчанию.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string         `yaml:"env" env:"ENV" env-default:"dev"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Logging  LoggingConfig  `yaml:"logging"`
	Auth     AuthConfig     `yaml:"-"` // только переменные окружения
	Push     PushConfig     `yaml:"-"` // только переменные окружения
	Avatar   AvatarConfig   `yaml:"-"` // только переменные окружения
}

type ServerConfig struct {
	Host string `yaml:"host" env:"SERVER_HOST" env-default:"localhost"`
	Port int    `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"5432"`
	Name     string `yaml:"name" env:"DB_NAME" env-default:"myapp"`
	Username string `yaml:"username" env:"DB_USERNAME" env-default:"postgres"`
	Password string `yaml:"password" env:"DB_PASSWORD" env-default:"password"`
	SSLMode  string `yaml:"sslmode" env:"DB_SSLMODE" env-default:"disable"`

	// Пул соединений
	MaxConns        int32         `yaml:"max_conns" env:"DB_MAX_CONNS" env-default:"10"`
	MinConns        int32         `yaml:"min_conns" env:"DB_MIN_CONNS" env-default:"0"`
	MaxConnLifetime time.Duration `yaml:"max_conn_lifetime" env:"DB_MAX_CONN_LIFETIME" env-default:"30m"`
}

type LoggingConfig struct {
	Level string `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
}

// AuthConfig — настройки модуля auth. Читаются только из переменных окружения.
// Секреты (ключи JWT) обязательны для запуска API: их наличие проверяет ValidateAuth,
// которую вызывает cmd/api. cmd/migrate и cmd/generate ключей не требуют.
type AuthConfig struct {
	// JWT (EdDSA / Ed25519).
	JWTPrivateKey string   `yaml:"-" env:"AUTH_JWT_PRIVATE_KEY"`                   // base64 или PEM
	JWTPublicKeys []string `yaml:"-" env:"AUTH_JWT_PUBLIC_KEYS" env-separator:","` // kid:key — для проверки и ротации
	JWTKID        string   `yaml:"-" env:"AUTH_JWT_KID"`
	JWTIssuer     string   `yaml:"-" env:"AUTH_JWT_ISSUER"`
	JWTAudience   string   `yaml:"-" env:"AUTH_JWT_AUDIENCE"`

	// Время жизни токенов и сессий.
	AccessTTL         time.Duration `yaml:"-" env:"AUTH_ACCESS_TTL" env-default:"15m"`
	RefreshTTL        time.Duration `yaml:"-" env:"AUTH_REFRESH_TTL" env-default:"720h"`
	RefreshAbsTTL     time.Duration `yaml:"-" env:"AUTH_REFRESH_ABS_TTL" env-default:"2160h"`
	RefreshReuseGrace time.Duration `yaml:"-" env:"AUTH_REFRESH_REUSE_GRACE" env-default:"10s"`
	RefreshCookie     bool          `yaml:"-" env:"AUTH_REFRESH_COOKIE" env-default:"false"`
	MaxSessions       int           `yaml:"-" env:"AUTH_MAX_SESSIONS" env-default:"10"`

	// Argon2id.
	ArgonMemoryKiB  uint32 `yaml:"-" env:"AUTH_ARGON_MEMORY_KIB" env-default:"65536"`
	ArgonTime       uint32 `yaml:"-" env:"AUTH_ARGON_TIME" env-default:"3"`
	ArgonThreads    uint8  `yaml:"-" env:"AUTH_ARGON_THREADS" env-default:"4"`
	HashConcurrency int    `yaml:"-" env:"AUTH_HASH_CONCURRENCY" env-default:"0"` // 0 → число CPU

	// Доверенные прокси (CIDR), от которых принимаются X-Forwarded-For / X-Real-IP.
	TrustedProxyCIDRs []string `yaml:"-" env:"TRUSTED_PROXY_CIDRS" env-separator:","`
}

// PushConfig - настройки push-уведомлений (FCM). Читаются только из переменных окружения: ключ сервисного
// аккаунта - секрет. Без учётных данных сервер не отправляет push, а пишет их в лог (режим разработки).
type PushConfig struct {
	// Ключ сервисного аккаунта Firebase: путь к JSON-файлу или сам JSON (второе удобно для секретов в окружении).
	FCMCredentialsFile string `yaml:"-" env:"FCM_CREDENTIALS_FILE"`
	FCMCredentialsJSON string `yaml:"-" env:"FCM_CREDENTIALS_JSON"`
	// Идентификатор проекта Firebase; пусто - берётся из project_id ключа.
	FCMProjectID string `yaml:"-" env:"FCM_PROJECT_ID"`
	// Час (UTC), начиная с которого запускается ежедневная рассылка (скорое/пропущенное списание, пробный период).
	DailyHourUTC int `yaml:"-" env:"PUSH_DAILY_HOUR_UTC" env-default:"6"`
}

// Configured сообщает, заданы ли учётные данные FCM.
func (p PushConfig) Configured() bool {
	return p.FCMCredentialsJSON != "" || p.FCMCredentialsFile != ""
}

// Credentials возвращает JSON ключа сервисного аккаунта: FCM_CREDENTIALS_JSON имеет приоритет над файлом.
func (p PushConfig) Credentials() ([]byte, error) {
	if p.FCMCredentialsJSON != "" {
		return []byte(p.FCMCredentialsJSON), nil
	}
	if p.FCMCredentialsFile == "" {
		return nil, errors.New("FCM credentials are not configured")
	}
	b, err := os.ReadFile(p.FCMCredentialsFile)
	if err != nil {
		return nil, fmt.Errorf("read FCM_CREDENTIALS_FILE: %w", err)
	}
	return b, nil
}

func (p PushConfig) validate() []error {
	if p.DailyHourUTC < 0 || p.DailyHourUTC > 23 {
		return []error{fmt.Errorf("push: PUSH_DAILY_HOUR_UTC must be 0..23, got %d", p.DailyHourUTC)}
	}
	return nil
}

// AvatarConfig - хранилище аватаров. local - каталог на диске (разработка, один экземпляр), s3 - любое
// S3-совместимое хранилище (AWS S3, MinIO, Cloudflare R2, Yandex Object Storage...). Ключи доступа - секреты:
// только переменные окружения.
type AvatarConfig struct {
	Storage string `yaml:"-" env:"AVATAR_STORAGE" env-default:"local"` // local | s3
	// PublicBaseURL - публичный адрес, под которым клиенты читают аватары: домен CDN перед бакетом либо, для
	// local, адрес раздачи (по умолчанию http://localhost:<порт>/media).
	PublicBaseURL string `yaml:"-" env:"AVATAR_PUBLIC_BASE_URL"`
	LocalDir      string `yaml:"-" env:"AVATAR_LOCAL_DIR" env-default:"./media"`

	S3Endpoint        string `yaml:"-" env:"S3_ENDPOINT"`
	S3Region          string `yaml:"-" env:"S3_REGION" env-default:"us-east-1"`
	S3Bucket          string `yaml:"-" env:"S3_BUCKET"`
	S3AccessKeyID     string `yaml:"-" env:"S3_ACCESS_KEY_ID"`
	S3SecretAccessKey string `yaml:"-" env:"S3_SECRET_ACCESS_KEY"`
	// S3PathStyle: адреса вида https://endpoint/bucket/key (MinIO, R2, большинство S3-совместимых).
	// false - https://bucket.endpoint/key (virtual-hosted, AWS).
	S3PathStyle bool `yaml:"-" env:"S3_PATH_STYLE" env-default:"true"`
}

// EffectivePublicBaseURL возвращает PublicBaseURL, а для local без явного значения - адрес раздачи /media.
func (a AvatarConfig) EffectivePublicBaseURL(port int) string {
	if a.PublicBaseURL != "" {
		return a.PublicBaseURL
	}
	return fmt.Sprintf("http://localhost:%d/media", port)
}

func validHTTPURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (a AvatarConfig) validate() []error {
	var errs []error
	if a.PublicBaseURL != "" && !validHTTPURL(a.PublicBaseURL) {
		errs = append(errs, errors.New("avatar: AVATAR_PUBLIC_BASE_URL must be an http(s) URL"))
	}
	switch a.Storage {
	case "local":
		if a.LocalDir == "" {
			errs = append(errs, errors.New("avatar: AVATAR_LOCAL_DIR must not be empty"))
		}
	case "s3":
		if !validHTTPURL(a.S3Endpoint) {
			errs = append(errs, errors.New("avatar: S3_ENDPOINT must be an http(s) URL when AVATAR_STORAGE=s3"))
		}
		if a.S3Bucket == "" || a.S3AccessKeyID == "" || a.S3SecretAccessKey == "" {
			errs = append(errs, errors.New("avatar: S3_BUCKET, S3_ACCESS_KEY_ID and S3_SECRET_ACCESS_KEY are required when AVATAR_STORAGE=s3"))
		}
		if a.PublicBaseURL == "" {
			errs = append(errs, errors.New("avatar: AVATAR_PUBLIC_BASE_URL (CDN or bucket domain) is required when AVATAR_STORAGE=s3"))
		}
	default:
		errs = append(errs, fmt.Errorf("avatar: AVATAR_STORAGE must be local or s3, got %q", a.Storage))
	}
	return errs
}

// LoadConfig читает конфиг. Если path пуст или файла нет — используются только
// переменные окружения и значения по умолчанию.
func LoadConfig(path string) (*Config, error) {
	var cfg Config

	var err error
	if path != "" && fileExists(path) {
		err = cleanenv.ReadConfig(path, &cfg)
	} else {
		err = cleanenv.ReadEnv(&cfg)
	}
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &cfg, nil
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// Validate проверяет значения конфигурации.
func (c *Config) Validate() error {
	var errs []error

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		errs = append(errs, fmt.Errorf("server.port out of range: %d", c.Server.Port))
	}
	d := c.Database
	if d.Host == "" || d.Name == "" || d.Username == "" {
		errs = append(errs, errors.New("database host, name and username must not be empty"))
	}
	if d.Port < 1 || d.Port > 65535 {
		errs = append(errs, fmt.Errorf("database.port out of range: %d", d.Port))
	}
	switch d.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		errs = append(errs, fmt.Errorf("database.sslmode invalid: %q", d.SSLMode))
	}
	if d.MaxConns < 1 || d.MinConns < 0 || d.MinConns > d.MaxConns {
		errs = append(errs, fmt.Errorf("database pool invalid: min=%d max=%d", d.MinConns, d.MaxConns))
	}
	switch c.Logging.Level {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("logging.level invalid: %q", c.Logging.Level))
	}
	errs = append(errs, c.Auth.validateParams()...)
	errs = append(errs, c.Push.validate()...)
	errs = append(errs, c.Avatar.validate()...)
	return errors.Join(errs...)
}

// validateParams проверяет несекретные параметры auth (они всегда имеют значения по умолчанию).
func (a AuthConfig) validateParams() []error {
	var errs []error
	if a.AccessTTL <= 0 || a.RefreshTTL <= 0 || a.RefreshAbsTTL <= 0 {
		errs = append(errs, errors.New("auth: AUTH_ACCESS_TTL, AUTH_REFRESH_TTL and AUTH_REFRESH_ABS_TTL must be positive"))
	}
	if a.RefreshAbsTTL < a.RefreshTTL {
		errs = append(errs, errors.New("auth: AUTH_REFRESH_ABS_TTL must be >= AUTH_REFRESH_TTL"))
	}
	if a.RefreshReuseGrace < 0 {
		errs = append(errs, errors.New("auth: AUTH_REFRESH_REUSE_GRACE must not be negative"))
	}
	if a.MaxSessions < 1 {
		errs = append(errs, fmt.Errorf("auth: AUTH_MAX_SESSIONS must be >= 1, got %d", a.MaxSessions))
	}
	if a.ArgonMemoryKiB < 8 || a.ArgonTime < 1 || a.ArgonThreads < 1 {
		errs = append(errs, errors.New("auth: invalid AUTH_ARGON_* parameters"))
	}
	if a.HashConcurrency < 0 {
		errs = append(errs, fmt.Errorf("auth: AUTH_HASH_CONCURRENCY must be >= 0, got %d", a.HashConcurrency))
	}
	for _, c := range a.TrustedProxyCIDRs {
		if _, _, err := net.ParseCIDR(c); err != nil {
			errs = append(errs, fmt.Errorf("auth: TRUSTED_PROXY_CIDRS contains invalid CIDR %q", c))
		}
	}
	return errs
}

// ValidateAuth проверяет обязательные секреты auth. Вызывается при старте API.
// Значения ключей в сообщения об ошибках не попадают.
func (c *Config) ValidateAuth() error {
	a := c.Auth
	var errs []error
	if a.JWTPrivateKey == "" {
		errs = append(errs, errors.New("AUTH_JWT_PRIVATE_KEY is required"))
	}
	if len(a.JWTPublicKeys) == 0 {
		errs = append(errs, errors.New("AUTH_JWT_PUBLIC_KEYS is required (format kid:key,kid2:key2)"))
	}
	if a.JWTKID == "" {
		errs = append(errs, errors.New("AUTH_JWT_KID is required"))
	}
	if a.JWTIssuer == "" || a.JWTAudience == "" {
		errs = append(errs, errors.New("AUTH_JWT_ISSUER and AUTH_JWT_AUDIENCE are required"))
	}
	return errors.Join(errs...)
}

func (c *Config) IsProduction() bool { return c.Env == "production" || c.Env == "prod" }

// Addr — адрес HTTP-сервера host:port.
func (s ServerConfig) Addr() string { return net.JoinHostPort(s.Host, strconv.Itoa(s.Port)) }

// DSN возвращает строку подключения к основной БД.
func (d DatabaseConfig) DSN() string { return d.DSNForDB(d.Name) }

// DSNForDB возвращает DSN к произвольной БД на том же сервере (нужно для создания БД).
func (d DatabaseConfig) DSNForDB(dbName string) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.Username, d.Password),
		Host:     net.JoinHostPort(d.Host, strconv.Itoa(d.Port)),
		Path:     "/" + dbName,
		RawQuery: url.Values{"sslmode": []string{d.SSLMode}}.Encode(),
	}
	return u.String()
}
