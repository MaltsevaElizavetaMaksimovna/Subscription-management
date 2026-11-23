package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/platform/clock"
	userdomain "subscriptions_analyze/internal/users/domain"
)

const (
	loginFailLimit  = 5
	loginFailWindow = 15 * time.Minute

	maxUserAgentRunes = 512
	maxIPLen          = 45
)

// Config — параметры сессий.
type Config struct {
	AccessTTL     time.Duration
	RefreshTTL    time.Duration // скользящий срок refresh
	RefreshAbsTTL time.Duration // абсолютный предел жизни цепочки
	ReuseGrace    time.Duration // окно параллельных refresh одним токеном
	MaxSessions   int           // лимит живых семей на пользователя
}

// Deps — зависимости сервиса (только порты).
type Deps struct {
	Tx       domain.TxRunner
	Users    userdomain.UserRepository
	Sessions domain.SessionRepository
	Hasher   domain.PasswordHasher
	Tokens   domain.AccessTokenManager
	Revoked  domain.RevokedSIDStore
	Limiter  domain.RateLimiter
	Clock    clock.Clock
	Log      *slog.Logger
	Config   Config
	// OnRegistered - необязательный хук: вызывается в транзакции регистрации после создания пользователя
	// (например, выдача ему «доступных» карт). Ошибка отменяет регистрацию.
	OnRegistered func(ctx context.Context, userID uuid.UUID) error
}

// Service реализует сценарии auth.
type Service struct{ d Deps }

func NewService(d Deps) *Service {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	return &Service{d: d}
}

// AuthResult — результат выдачи токенов.
type AuthResult struct {
	AccessToken      string
	ExpiresIn        int // секунд
	RefreshToken     string
	RefreshExpiresIn int // секунд
	User             userdomain.User
}

// RegisterInput — вход регистрации.
type RegisterInput struct {
	Email       string
	Password    string
	DisplayName *string
}

type LoginInput struct{ Email, Password string }

// SessionView — активная сессия для списка.
type SessionView struct {
	domain.SessionInfo
	Current bool
}

// ---- вспомогательное -----------------------------------------------------

func newRefreshToken() (raw string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", nil, fmt.Errorf("read random: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, hashToken(raw), nil
}

func hashToken(raw string) []byte {
	h := sha256.Sum256([]byte(raw))
	return h[:]
}

func (s *Service) cleanMeta(m domain.ClientMeta) domain.ClientMeta {
	m.UserAgent = truncateRunes(m.UserAgent, maxUserAgentRunes)
	if len(m.IP) > maxIPLen {
		m.IP = m.IP[:maxIPLen]
	}
	return m
}

// markRevoked заносит sid в список мгновенного отзыва access (TTL = TTL access).
// Ошибки только логируются: доступность важнее (fail-open).
func (s *Service) markRevoked(ctx context.Context, sids ...uuid.UUID) {
	for _, sid := range sids {
		if err := s.d.Revoked.Revoke(ctx, sid, s.d.Config.AccessTTL); err != nil {
			s.d.Log.ErrorContext(ctx, "revoke sid in store failed (access token stays valid until expiry)",
				"sid", sid, "error", err)
		}
	}
}

// newTokenPair создаёт строку refresh в семье и выпускает access. Вызывается внутри транзакции.
func (s *Service) newTokenPair(ctx context.Context, user *userdomain.User, familyID uuid.UUID,
	familyCreatedAt, absExpires time.Time, parentID *uuid.UUID, meta domain.ClientMeta, now time.Time) (*AuthResult, error) {

	raw, hash, err := newRefreshToken()
	if err != nil {
		return nil, err
	}
	expires := now.Add(s.d.Config.RefreshTTL)
	if absExpires.Before(expires) {
		expires = absExpires
	}
	sess := &domain.Session{
		FamilyID: familyID, UserID: user.ID, TokenHash: hash, ParentID: parentID,
		UserAgent: meta.UserAgent, IP: meta.IP,
		FamilyCreatedAt: familyCreatedAt, CreatedAt: now, ExpiresAt: expires, AbsoluteExpiresAt: absExpires,
	}
	if err := s.d.Sessions.Create(ctx, sess); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	access, claims, err := s.d.Tokens.Issue(user.ID, familyID, now)
	if err != nil {
		return nil, err
	}
	return &AuthResult{
		AccessToken: access, ExpiresIn: int(claims.ExpiresAt.Sub(now).Seconds()),
		RefreshToken: raw, RefreshExpiresIn: int(expires.Sub(now).Seconds()),
		User: *user,
	}, nil
}

// issueSession начинает новую семью (новый вход). Внутри транзакции: сериализует выдачу сессий
// пользователя и отзывает самые старые семьи сверх лимита. Возвращает отозванные sid.
func (s *Service) issueSession(ctx context.Context, user *userdomain.User, meta domain.ClientMeta, now time.Time) (*AuthResult, []uuid.UUID, error) {
	if err := s.d.Sessions.LockUser(ctx, user.ID); err != nil {
		return nil, nil, fmt.Errorf("lock user: %w", err)
	}
	fams, err := s.d.Sessions.ActiveFamilies(ctx, user.ID, now)
	if err != nil {
		return nil, nil, err
	}
	var revoked []uuid.UUID
	for len(fams) >= s.d.Config.MaxSessions {
		oldest := fams[0]
		fams = fams[1:]
		if _, err := s.d.Sessions.RevokeFamily(ctx, oldest.ID, domain.RevokeLimit, now); err != nil {
			return nil, nil, err
		}
		revoked = append(revoked, oldest.ID)
	}
	res, err := s.newTokenPair(ctx, user, uuid.New(), now, now.Add(s.d.Config.RefreshAbsTTL), nil, meta, now)
	if err != nil {
		return nil, nil, err
	}
	return res, revoked, nil
}

// ---- сценарии ------------------------------------------------------------

// Register регистрирует email-аккаунт и выдаёт пару токенов. Одна транзакция БД.
func (s *Service) Register(ctx context.Context, in RegisterInput, meta domain.ClientMeta) (*AuthResult, error) {
	meta = s.cleanMeta(meta)
	fields := map[string]string{}
	email, err := NormalizeEmail(in.Email)
	if err != nil {
		fields["email"] = err.Error()
	}
	pw := NormalizePassword(in.Password)
	if err := CheckNewPassword(pw); err != nil {
		fields["password"] = err.Error()
	}
	name, err := normalizeDisplayName(in.DisplayName)
	if err != nil {
		fields["display_name"] = err.Error()
	}
	if len(fields) > 0 {
		return nil, &domain.ValidationError{Fields: fields}
	}

	hash, err := s.d.Hasher.Hash(ctx, pw) // вне транзакции: не держим соединение на время хеширования
	if err != nil {
		return nil, err
	}

	var res *AuthResult
	var revoked []uuid.UUID
	err = s.d.Tx.WithTx(ctx, func(ctx context.Context) error {
		user := &userdomain.User{Email: email, PasswordHash: hash, DisplayName: name}
		if err := s.d.Users.Create(ctx, user); err != nil {
			if errors.Is(err, userdomain.ErrConflict) {
				return domain.ErrEmailTaken
			}
			return fmt.Errorf("create user: %w", err)
		}
		if s.d.OnRegistered != nil {
			if err := s.d.OnRegistered(ctx, user.ID); err != nil {
				return fmt.Errorf("on registered: %w", err)
			}
		}
		var err error
		res, revoked, err = s.issueSession(ctx, user, meta, s.d.Clock.Now())
		return err
	})
	if err != nil {
		return nil, err
	}
	s.markRevoked(ctx, revoked...)
	return res, nil
}

func loginFailKey(email, ip string) string { return "auth:login_fail:" + email + "|" + ip }

// Login — вход по email и паролю. Любая ошибка учётных данных — ErrInvalidCredentials;
// для неизвестного email выполняется проверка против фиктивного хеша (одинаковое время ответа).
func (s *Service) Login(ctx context.Context, in LoginInput, meta domain.ClientMeta) (*AuthResult, error) {
	meta = s.cleanMeta(meta)
	fields := map[string]string{}
	email := ""
	if e := stringsTrimLower(in.Email); e == "" {
		fields["email"] = "обязательное поле"
	} else {
		email = e
	}
	pw := NormalizePassword(in.Password)
	if err := CheckLoginPassword(pw); err != nil {
		fields["password"] = err.Error()
	}
	if len(fields) > 0 {
		return nil, &domain.ValidationError{Fields: fields}
	}

	// Временная пауза после серии неудач (email+IP). Применяется одинаково к любым email.
	failKey := loginFailKey(email, meta.IP)
	if n, ttl, err := s.d.Limiter.Count(ctx, failKey); err != nil {
		s.d.Log.ErrorContext(ctx, "rate limiter unavailable (fail-open)", "error", err)
	} else if n >= loginFailLimit {
		return nil, &domain.RateLimitedError{RetryAfter: ttl}
	}

	fail := func() error {
		if _, _, err := s.d.Limiter.Incr(ctx, failKey, loginFailWindow); err != nil {
			s.d.Log.ErrorContext(ctx, "rate limiter unavailable (fail-open)", "error", err)
		}
		return domain.ErrInvalidCredentials
	}

	user, err := s.d.Users.GetByEmail(ctx, email)
	if err != nil && !errors.Is(err, userdomain.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		if derr := s.d.Hasher.VerifyDummy(ctx, pw); derr != nil {
			return nil, derr
		}
		return nil, fail()
	}

	ok, rehash, err := s.d.Hasher.Verify(ctx, pw, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !ok || user.DisabledAt != nil {
		return nil, fail()
	}
	if err := s.d.Limiter.Reset(ctx, failKey); err != nil {
		s.d.Log.ErrorContext(ctx, "rate limiter unavailable (fail-open)", "error", err)
	}

	if rehash { // параметры сохранённого хеша слабее текущих → обновляем после успешного входа
		if nh, herr := s.d.Hasher.Hash(ctx, pw); herr != nil {
			s.d.Log.WarnContext(ctx, "password rehash failed", "user_id", user.ID, "error", herr)
		} else if uerr := s.d.Users.UpdatePasswordHash(ctx, user.ID, nh); uerr != nil {
			s.d.Log.WarnContext(ctx, "password rehash save failed", "user_id", user.ID, "error", uerr)
		}
	}

	var res *AuthResult
	var revoked []uuid.UUID
	err = s.d.Tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		res, revoked, err = s.issueSession(ctx, user, meta, s.d.Clock.Now())
		return err
	})
	if err != nil {
		return nil, err
	}
	s.markRevoked(ctx, revoked...)
	return res, nil
}

// Refresh — ротация refresh-токена (одна транзакция, SELECT ... FOR UPDATE по token_hash).
func (s *Service) Refresh(ctx context.Context, rawToken string, meta domain.ClientMeta) (*AuthResult, error) {
	if rawToken == "" {
		return nil, domain.ErrInvalidRefreshToken
	}
	meta = s.cleanMeta(meta)
	hash := hashToken(rawToken)

	var (
		res        *AuthResult
		outcome    error      // доменная ошибка, не требующая отката транзакции
		reuseFam   *uuid.UUID // семья, отозванная из-за повторного использования
		reuseOwner uuid.UUID
	)
	err := s.d.Tx.WithTx(ctx, func(ctx context.Context) error {
		now := s.d.Clock.Now()
		sess, err := s.d.Sessions.GetByHashForUpdate(ctx, hash)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				outcome = domain.ErrInvalidRefreshToken
				return nil
			}
			return err
		}
		if sess.RevokedAt != nil {
			outcome = domain.ErrSessionRevoked
			return nil
		}
		if !now.Before(sess.ExpiresAt) || !now.Before(sess.AbsoluteExpiresAt) {
			outcome = domain.ErrSessionExpired
			return nil
		}
		if sess.UsedAt != nil {
			if now.Sub(*sess.UsedAt) <= s.d.Config.ReuseGrace {
				// Параллельный запрос мобильного клиента: отказываем без отзыва семьи.
				outcome = domain.ErrInvalidRefreshToken
				return nil
			}
			// Повторное использование вне grace — считаем кражей: семья отзывается (коммитим!).
			if _, err := s.d.Sessions.RevokeFamily(ctx, sess.FamilyID, domain.RevokeReuseDetected, now); err != nil {
				return err
			}
			reuseFam, reuseOwner = &sess.FamilyID, sess.UserID
			outcome = domain.ErrSessionRevoked
			return nil
		}

		user, err := s.d.Users.GetByID(ctx, sess.UserID)
		if err != nil {
			if errors.Is(err, userdomain.ErrNotFound) {
				outcome = domain.ErrUnauthorized
				return nil
			}
			return err
		}
		if user.DisabledAt != nil {
			outcome = domain.ErrUnauthorized
			return nil
		}
		if err := s.d.Sessions.MarkUsed(ctx, sess.ID, now); err != nil {
			return err
		}
		res, err = s.newTokenPair(ctx, user, sess.FamilyID, sess.FamilyCreatedAt, sess.AbsoluteExpiresAt, &sess.ID, meta, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	if reuseFam != nil {
		s.markRevoked(ctx, *reuseFam)
		s.d.Log.WarnContext(ctx, "refresh token reuse detected: session family revoked",
			"user_id", reuseOwner, "sid", *reuseFam)
	}
	if outcome != nil {
		return nil, outcome
	}
	return res, nil
}

// Logout отзывает текущую семью (идемпотентно).
func (s *Service) Logout(ctx context.Context, userID, sid uuid.UUID) error {
	err := s.d.Sessions.RevokeUserFamily(ctx, userID, sid, domain.RevokeLogout, s.d.Clock.Now())
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	s.markRevoked(ctx, sid)
	return nil
}

// LogoutAll отзывает все семьи пользователя.
func (s *Service) LogoutAll(ctx context.Context, userID, currentSID uuid.UUID) error {
	fams, err := s.d.Sessions.RevokeAllByUser(ctx, userID, nil, domain.RevokeLogoutAll, s.d.Clock.Now())
	if err != nil {
		return err
	}
	s.markRevoked(ctx, append(fams, currentSID)...)
	return nil
}

// Me возвращает профиль.
func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*userdomain.User, error) {
	u, err := s.d.Users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, userdomain.ErrNotFound) {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}
	if u.DisabledAt != nil {
		return nil, domain.ErrUnauthorized
	}
	return u, nil
}

// UpdateDisplayName меняет отображаемое имя и возвращает обновлённый профиль. Пробелы по краям
// обрезаются; nil, пустая и состоящая из пробелов строка удаляют имя; максимум 100 символов
// (иначе ValidationError по полю display_name). Отсутствующий или отключённый пользователь - ErrUnauthorized.
func (s *Service) UpdateDisplayName(ctx context.Context, userID uuid.UUID, raw *string) (*userdomain.User, error) {
	name, err := normalizeDisplayName(raw)
	if err != nil {
		return nil, &domain.ValidationError{Fields: map[string]string{"display_name": err.Error()}}
	}
	if _, err := s.Me(ctx, userID); err != nil { // проверка, что пользователь существует и не отключён
		return nil, err
	}
	if err := s.d.Users.UpdateDisplayName(ctx, userID, name); err != nil {
		if errors.Is(err, userdomain.ErrNotFound) {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}
	return s.Me(ctx, userID)
}

// Sessions — активные сессии пользователя.
func (s *Service) Sessions(ctx context.Context, userID, currentSID uuid.UUID) ([]SessionView, error) {
	list, err := s.d.Sessions.ListActive(ctx, userID, s.d.Clock.Now())
	if err != nil {
		return nil, err
	}
	out := make([]SessionView, 0, len(list))
	for _, it := range list {
		out = append(out, SessionView{SessionInfo: it, Current: it.ID == currentSID})
	}
	return out, nil
}

// RevokeSession отзывает сессию пользователя; чужая или несуществующая — ErrNotFound.
func (s *Service) RevokeSession(ctx context.Context, userID, familyID uuid.UUID) error {
	if err := s.d.Sessions.RevokeUserFamily(ctx, userID, familyID, domain.RevokeUser, s.d.Clock.Now()); err != nil {
		return err
	}
	s.markRevoked(ctx, familyID)
	return nil
}

// ChangePassword меняет пароль и отзывает все остальные сессии.
func (s *Service) ChangePassword(ctx context.Context, userID, currentSID uuid.UUID, current, newPassword string) error {
	user, err := s.Me(ctx, userID)
	if err != nil {
		return err
	}
	fields := map[string]string{}
	cur := NormalizePassword(current)
	if err := CheckLoginPassword(cur); err != nil {
		fields["current_password"] = err.Error()
	}
	np := NormalizePassword(newPassword)
	if err := CheckNewPassword(np); err != nil {
		fields["new_password"] = err.Error()
	}
	if len(fields) > 0 {
		return &domain.ValidationError{Fields: fields}
	}

	ok, _, err := s.d.Hasher.Verify(ctx, cur, user.PasswordHash)
	if err != nil {
		return err
	}
	if !ok {
		return domain.NewValidationError("current_password", "неверный текущий пароль")
	}
	hash, err := s.d.Hasher.Hash(ctx, np)
	if err != nil {
		return err
	}

	var revoked []uuid.UUID
	err = s.d.Tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.d.Users.UpdatePasswordHash(ctx, userID, hash); err != nil {
			return err
		}
		var err error
		revoked, err = s.d.Sessions.RevokeAllByUser(ctx, userID, &currentSID, domain.RevokePasswordChange, s.d.Clock.Now())
		return err
	})
	if err != nil {
		return err
	}
	s.markRevoked(ctx, revoked...)
	return nil
}
