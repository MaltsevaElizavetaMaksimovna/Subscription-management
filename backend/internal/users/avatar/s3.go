package avatar

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// S3Config - параметры S3-совместимого хранилища (AWS S3, MinIO, Cloudflare R2, Yandex Object Storage и др.).
type S3Config struct {
	Endpoint        string // например https://s3.eu-central-1.amazonaws.com или https://storage.yandexcloud.net
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	// PathStyle: адреса вида https://endpoint/bucket/key (MinIO, R2, большинство S3-совместимых);
	// false - https://bucket.endpoint/key (virtual-hosted, AWS).
	PathStyle bool
	// PublicBaseURL - публичный адрес корня бакета, обычно домен CDN (https://cdn.example.com). Читают аватары
	// через него, а не через endpoint: бакет приватный, доступ CDN настраивается на стороне провайдера.
	PublicBaseURL string
	HTTPClient    *http.Client
	Now           func() time.Time
}

// S3Store реализует Store поверх S3 API (PutObject/DeleteObject с подписью SigV4). ACL не выставляются:
// в современных бакетах они отключены, публичный доступ - через политику бакета или CDN.
type S3Store struct {
	cfg  S3Config
	base *url.URL
	http *http.Client
	now  func() time.Time
}

var _ Store = (*S3Store)(nil)

// NewS3Store проверяет конфигурацию и создаёт хранилище. Сетевых запросов не делает.
func NewS3Store(cfg S3Config) (*S3Store, error) {
	base, err := url.Parse(cfg.Endpoint)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return nil, errors.New("s3: endpoint must be an http(s) URL")
	}
	switch {
	case cfg.Bucket == "":
		return nil, errors.New("s3: bucket is required")
	case cfg.AccessKeyID == "" || cfg.SecretAccessKey == "":
		return nil, errors.New("s3: access key id and secret access key are required")
	case cfg.PublicBaseURL == "":
		return nil, errors.New("s3: public base URL is required")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	s := &S3Store{cfg: cfg, base: base, http: cfg.HTTPClient, now: cfg.Now}
	if s.http == nil {
		s.http = &http.Client{Timeout: 15 * time.Second}
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s, nil
}

// objectURL строит адрес объекта по стилю адресации.
func (s *S3Store) objectURL(key string) *url.URL {
	u := *s.base
	if s.cfg.PathStyle {
		u.Path = "/" + s.cfg.Bucket + "/" + key
	} else {
		u.Host = s.cfg.Bucket + "." + s.base.Host
		u.Path = "/" + key
	}
	u.RawPath = ""
	return &u
}

func (s *S3Store) do(ctx context.Context, method, key string, body []byte, contentType string) (*http.Response, error) {
	if err := checkKey(key); err != nil {
		return nil, err
	}
	u := s.objectURL(key)
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.ContentLength = int64(len(body))
	payloadHash := sha256Hex(body)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Cache-Control", CacheControl)
	}
	signV4(req, payloadHash, s.cfg.AccessKeyID, s.cfg.SecretAccessKey, s.cfg.Region, "s3", s.now(),
		[]string{"x-amz-content-sha256"})
	return s.http.Do(req)
}

func (s *S3Store) Put(ctx context.Context, key string, data []byte, contentType string) (retErr error) {
	resp, err := s.do(ctx, http.MethodPut, key, data, contentType)
	if err != nil {
		return fmt.Errorf("s3 put: %w", err)
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("s3 put: close response body: %w", err))
		}
	}()

	if resp.StatusCode/100 != 2 {
		return s3Error("put", resp)
	}

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	return nil
}

func (s *S3Store) Delete(ctx context.Context, key string) (retErr error) {
	resp, err := s.do(ctx, http.MethodDelete, key, nil, "")
	if err != nil {
		return fmt.Errorf("s3 delete: %w", err)
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("s3 delete: close response body: %w", err))
		}
	}()

	if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
		return s3Error("delete", resp)
	}

	return nil
}

// s3Error собирает ошибку из статуса и кода ошибки S3 (<Code>...</Code>); тело целиком не включается.
func s3Error(op string, resp *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<10))
	code := ""
	if i := strings.Index(string(b), "<Code>"); i >= 0 {
		if j := strings.Index(string(b[i:]), "</Code>"); j > 0 {
			code = string(b[i+len("<Code>") : i+j])
		}
	}
	return fmt.Errorf("s3 %s: HTTP %d %s", op, resp.StatusCode, code)
}

func (s *S3Store) URL(key string) string {
	return strings.TrimRight(s.cfg.PublicBaseURL, "/") + "/" + key
}

func (s *S3Store) KeyFromURL(u string) (string, bool) {
	return keyFromPublicURL(s.cfg.PublicBaseURL, u)
}
