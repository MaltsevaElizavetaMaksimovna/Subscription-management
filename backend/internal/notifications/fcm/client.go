// Package fcm - отправка push через Firebase Cloud Messaging HTTP v1 API.
//
// Авторизация - сервисный аккаунт Firebase (JSON-ключ): по нему клиент подписывает JWT (RS256) и обменивает
// его на OAuth2-токен доступа с областью firebase.messaging, токен кэшируется до истечения. Секретный ключ
// существует только на сервере; клиентское приложение передаёт лишь регистрационный FCM-токен.
package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"subscriptions_analyze/internal/notifications/domain"
)

const (
	scope           = "https://www.googleapis.com/auth/firebase.messaging"
	defaultEndpoint = "https://fcm.googleapis.com"
	defaultTokenURI = "https://oauth2.googleapis.com/token"
	maxResponseBody = 64 << 10
	tokenSkew       = time.Minute // обновляем токен доступа за минуту до истечения
)

// serviceAccount - используемые поля JSON-ключа сервисного аккаунта.
type serviceAccount struct {
	ProjectID    string `json:"project_id"`
	PrivateKeyID string `json:"private_key_id"`
	PrivateKey   string `json:"private_key"`
	ClientEmail  string `json:"client_email"`
	TokenURI     string `json:"token_uri"`
}

// Config - параметры клиента.
type Config struct {
	// Credentials - содержимое JSON-ключа сервисного аккаунта.
	Credentials []byte
	// ProjectID - идентификатор проекта Firebase; пусто - берётся из ключа.
	ProjectID string
	// Endpoint - базовый адрес FCM (для тестов); пусто - https://fcm.googleapis.com.
	Endpoint   string
	HTTPClient *http.Client
	Now        func() time.Time
}

// Client реализует domain.Sender поверх FCM HTTP v1.
type Client struct {
	sa         serviceAccount
	key        any
	projectID  string
	endpoint   string
	tokenURI   string
	http       *http.Client
	now        func() time.Time
	mu         sync.Mutex
	token      string
	tokenUntil time.Time
}

var _ domain.Sender = (*Client)(nil)

// New разбирает ключ сервисного аккаунта и создаёт клиент. Сетевых запросов не делает.
func New(cfg Config) (*Client, error) {
	var sa serviceAccount
	if err := json.Unmarshal(cfg.Credentials, &sa); err != nil {
		return nil, fmt.Errorf("fcm: credentials are not valid JSON: %w", err)
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, errors.New("fcm: credentials must contain client_email and private_key")
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(sa.PrivateKey))
	if err != nil {
		return nil, fmt.Errorf("fcm: bad private_key: %w", err)
	}
	c := &Client{sa: sa, key: key, projectID: cfg.ProjectID, endpoint: strings.TrimRight(cfg.Endpoint, "/"),
		tokenURI: sa.TokenURI, http: cfg.HTTPClient, now: cfg.Now}
	if c.projectID == "" {
		c.projectID = sa.ProjectID
	}
	if c.projectID == "" {
		return nil, errors.New("fcm: project id is not set (FCM_PROJECT_ID or project_id in credentials)")
	}
	if c.endpoint == "" {
		c.endpoint = defaultEndpoint
	}
	if c.tokenURI == "" {
		c.tokenURI = defaultTokenURI
	}
	if c.http == nil {
		c.http = &http.Client{Timeout: 10 * time.Second}
	}
	if c.now == nil {
		c.now = time.Now
	}
	return c, nil
}

// accessToken возвращает действующий OAuth2-токен, при необходимости получая новый.
func (c *Client) accessToken(ctx context.Context, force bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !force && c.token != "" && c.now().Before(c.tokenUntil) {
		return c.token, nil
	}

	now := c.now()
	claims := jwt.MapClaims{
		"iss": c.sa.ClientEmail, "scope": scope, "aud": c.tokenURI,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if c.sa.PrivateKeyID != "" {
		tok.Header["kid"] = c.sa.PrivateKeyID
	}
	assertion, err := tok.SignedString(c.key)
	if err != nil {
		return "", fmt.Errorf("fcm: sign assertion: %w", err)
	}

	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", &domain.TransientError{Err: fmt.Errorf("fcm: token request: %w", err)}
	}
	defer resp.Body.Close() //nolint
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("fcm: token endpoint returned %d", resp.StatusCode)
		if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
			return "", &domain.TransientError{Err: err, RetryAfter: retryAfter(resp)}
		}
		return "", err // ключ отклонён: постоянная ошибка настройки
	}
	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" {
		return "", errors.New("fcm: token endpoint returned an unexpected response")
	}
	if tr.ExpiresIn <= 0 {
		tr.ExpiresIn = 3600
	}
	c.token = tr.AccessToken
	c.tokenUntil = now.Add(time.Duration(tr.ExpiresIn)*time.Second - tokenSkew)
	return c.token, nil
}

// payload - тело запроса messages:send (формат из контракта).
type payload struct {
	Message message `json:"message"`
}
type message struct {
	Token        string            `json:"token"`
	Notification notification      `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
	Android      androidConfig     `json:"android"`
}
type notification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
type androidConfig struct {
	Notification androidNotification `json:"notification"`
}
type androidNotification struct {
	ChannelID string `json:"channel_id"`
}

func buildPayload(m domain.Message) payload {
	return payload{Message: message{
		Token:        m.Token,
		Notification: notification{Title: m.Title, Body: m.Body},
		Data:         m.Data,
		Android:      androidConfig{Notification: androidNotification{ChannelID: domain.ChannelID}},
	}}
}

// Send отправляет сообщение на один токен. Один раз повторяет запрос с новым токеном доступа, если FCM
// ответил 401 (токен доступа мог быть отозван). Классификацию ошибок см. в domain.Sender.
func (c *Client) Send(ctx context.Context, m domain.Message) error {
	body, err := json.Marshal(buildPayload(m))
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		tok, err := c.accessToken(ctx, attempt > 0)
		if err != nil {
			return err
		}
		status, header, respBody, err := c.post(ctx, tok, body)
		if err != nil {
			return &domain.TransientError{Err: fmt.Errorf("fcm: send: %w", err)}
		}
		if status == http.StatusUnauthorized && attempt == 0 {
			continue
		}
		return classify(status, header, respBody)
	}
}

func (c *Client) post(ctx context.Context, token string, body []byte) (int, http.Header, []byte, error) {
	u := fmt.Sprintf("%s/v1/projects/%s/messages:send", c.endpoint, url.PathEscape(c.projectID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close() //nolint
	b, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	return resp.StatusCode, resp.Header, b, nil
}

// errorBody - значимая часть ответа об ошибке FCM.
type errorBody struct {
	Error struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Details []struct {
			Type            string `json:"@type"`
			ErrorCode       string `json:"errorCode"`
			FieldViolations []struct {
				Field string `json:"field"`
			} `json:"fieldViolations"`
		} `json:"details"`
	} `json:"error"`
}

// classify превращает ответ FCM в ошибку нужного вида (nil для успеха).
func classify(status int, h http.Header, body []byte) error {
	if status >= 200 && status < 300 {
		return nil
	}
	var eb errorBody
	_ = json.Unmarshal(body, &eb)
	code := eb.Error.Status
	tokenField := false
	for _, d := range eb.Error.Details {
		if d.ErrorCode != "" {
			code = d.ErrorCode
		}
		for _, v := range d.FieldViolations {
			if strings.Contains(v.Field, "message.token") {
				tokenField = true
			}
		}
	}
	err := fmt.Errorf("fcm: HTTP %d %s", status, code) // тело ответа в текст ошибки не включаем

	switch {
	case code == "UNREGISTERED" || code == "SENDER_ID_MISMATCH" || status == http.StatusNotFound:
		return fmt.Errorf("%w: %v", domain.ErrInvalidToken, err)
	case code == "INVALID_ARGUMENT" && tokenField:
		// INVALID_ARGUMENT без указания на поле token - ошибка нашего сообщения, а не токена
		return fmt.Errorf("%w: %v", domain.ErrInvalidToken, err)
	case status == http.StatusTooManyRequests || status >= 500 || code == "QUOTA_EXCEEDED" ||
		code == "UNAVAILABLE" || code == "INTERNAL":
		return &domain.TransientError{Err: err, RetryAfter: retryAfter(&http.Response{Header: h})}
	}
	return err
}

// retryAfter читает Retry-After в секундах (дата HTTP не поддерживается: FCM присылает секунды).
func retryAfter(r *http.Response) time.Duration {
	if r == nil {
		return 0
	}
	if n, err := strconv.Atoi(strings.TrimSpace(r.Header.Get("Retry-After"))); err == nil && n > 0 {
		return time.Duration(n) * time.Second
	}
	return 0
}
