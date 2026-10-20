package token

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"subscriptions_analyze/internal/auth/domain"
)

const (
	typAccess = "access"
	leeway    = 30 * time.Second
)

// Config — параметры менеджера access-токенов.
type Config struct {
	PrivateKey ed25519.PrivateKey
	KID        string
	Issuer     string
	Audience   string
	AccessTTL  time.Duration
	// PublicKeys — ключи для проверки (kid → ключ). Публичный ключ подписывающего kid
	// достаётся из приватного ключа, если его нет в списке.
	PublicKeys map[string]ed25519.PublicKey
}

// Manager реализует domain.AccessTokenManager.
type Manager struct {
	cfg  Config
	keys map[string]ed25519.PublicKey
}

var _ domain.AccessTokenManager = (*Manager)(nil)

func NewManager(cfg Config) (*Manager, error) {
	if len(cfg.PrivateKey) != ed25519.PrivateKeySize {
		return nil, errors.New("token: invalid private key")
	}
	if cfg.KID == "" || cfg.Issuer == "" || cfg.Audience == "" || cfg.AccessTTL <= 0 {
		return nil, errors.New("token: kid, issuer, audience and access ttl are required")
	}
	keys := make(map[string]ed25519.PublicKey, len(cfg.PublicKeys)+1)
	for k, v := range cfg.PublicKeys {
		keys[k] = v
	}
	own := cfg.PrivateKey.Public().(ed25519.PublicKey)
	if pub, ok := keys[cfg.KID]; !ok {
		keys[cfg.KID] = own
	} else if !pub.Equal(own) {
		return nil, fmt.Errorf("token: public key for kid %q does not match the private key", cfg.KID)
	}
	return &Manager{cfg: cfg, keys: keys}, nil
}

type accessClaims struct {
	Type      string `json:"typ"`
	SessionID string `json:"sid"`
	Guest     bool   `json:"gst"`
	jwt.RegisteredClaims
}

// Issue выпускает access-токен: iss, aud, sub, sid, jti, iat, exp, typ=access, gst; заголовок kid.
func (m *Manager) Issue(userID, sid uuid.UUID, guest bool, now time.Time) (string, domain.AccessClaims, error) {
	now = now.UTC()
	exp := now.Add(m.cfg.AccessTTL)
	jti := uuid.NewString()
	c := accessClaims{
		Type: typAccess, SessionID: sid.String(), Guest: guest,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: m.cfg.Issuer, Audience: jwt.ClaimStrings{m.cfg.Audience},
			Subject: userID.String(), ID: jti,
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodEdDSA, c)
	t.Header["kid"] = m.cfg.KID
	signed, err := t.SignedString(m.cfg.PrivateKey)
	if err != nil {
		return "", domain.AccessClaims{}, fmt.Errorf("token: sign: %w", err)
	}
	return signed, domain.AccessClaims{
		UserID: userID, SessionID: sid, Guest: guest, JTI: jti, IssuedAt: now, ExpiresAt: exp,
	}, nil
}

// Parse проверяет подпись (только EdDSA), iss, aud, exp (leeway 30 с) и typ.
func (m *Manager) Parse(raw string, now time.Time) (*domain.AccessClaims, error) {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(m.cfg.Issuer),
		jwt.WithAudience(m.cfg.Audience),
		jwt.WithLeeway(leeway),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return now }),
	)
	var c accessClaims
	_, err := parser.ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		key, ok := m.keys[kid]
		if !ok {
			return nil, errors.New("unknown kid")
		}
		return key, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domain.ErrTokenExpired
		}
		return nil, domain.ErrUnauthorized
	}
	if c.Type != typAccess {
		return nil, domain.ErrUnauthorized
	}
	uid, err1 := uuid.Parse(c.Subject)
	sid, err2 := uuid.Parse(c.SessionID)
	if err1 != nil || err2 != nil {
		return nil, domain.ErrUnauthorized
	}
	out := &domain.AccessClaims{UserID: uid, SessionID: sid, Guest: c.Guest, JTI: c.ID}
	if c.IssuedAt != nil {
		out.IssuedAt = c.IssuedAt.Time
	}
	if c.ExpiresAt != nil {
		out.ExpiresAt = c.ExpiresAt.Time
	}
	return out, nil
}
