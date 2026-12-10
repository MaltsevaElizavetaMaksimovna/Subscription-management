package avatar

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	authdomain "subscriptions_analyze/internal/auth/domain"
	userdomain "subscriptions_analyze/internal/users/domain"
)

// Service - сценарии «загрузить аватар» и «удалить аватар».
type Service struct {
	Users userdomain.UserRepository
	Store Store
	Log   *slog.Logger
	// NewKeyID возвращает уникальную часть имени объекта; nil - 8 случайных байт в hex. Нужен для тестов.
	NewKeyID func() string

	slots chan struct{} // ограничитель числа одновременных перекодирований (CPU и память)
}

// DefaultConcurrency - сколько изображений перекодируется одновременно: при пределе 25 Мп это до ~100 МБ
// на изображение, а лишние запросы ждут очереди, а не раздувают память.
const DefaultConcurrency = 3

// slotWait - сколько запрос ждёт свободного слота, прежде чем получить 503 (переменная - для тестов).
var slotWait = 5 * time.Second

// NewService создаёт сервис; maxConcurrent <= 0 означает DefaultConcurrency.
func NewService(users userdomain.UserRepository, store Store, log *slog.Logger, maxConcurrent int) *Service {
	if maxConcurrent <= 0 {
		maxConcurrent = DefaultConcurrency
	}
	if log == nil {
		log = slog.Default()
	}
	return &Service{Users: users, Store: store, Log: log, slots: make(chan struct{}, maxConcurrent)}
}

func (s *Service) acquire(ctx context.Context) error {
	t := time.NewTimer(slotWait)
	defer t.Stop()
	select {
	case s.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return &authdomain.BusyError{RetryAfter: 5 * time.Second}
	}
}

func (s *Service) release() { <-s.slots }

func (s *Service) keyID() string {
	if s.NewKeyID != nil {
		return s.NewKeyID()
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Upload превращает загруженный файл в аватар пользователя и возвращает обновлённый профиль.
//
// Порядок: перекодирование -> запись нового объекта -> атомарная подмена avatar_url в БД (возвращает прежний
// адрес) -> удаление прежнего объекта. Ключ уникален для каждой загрузки (avatars/<user>/<id>.jpg), поэтому
// объекты неизменяемы и кэшируются CDN без инвалидации. Если БД не приняла новый адрес, свежий объект удаляется;
// если не удалился прежний - он остаётся «сиротой» (логируется), но пользователь не страдает.
func (s *Service) Upload(ctx context.Context, userID uuid.UUID, data []byte) (*userdomain.User, error) {
	if err := s.acquire(ctx); err != nil {
		return nil, err
	}
	jpg, err := Process(data)
	s.release()
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("avatars/%s/%s.jpg", userID, s.keyID())
	if err := s.Store.Put(ctx, key, jpg, "image/jpeg"); err != nil {
		return nil, fmt.Errorf("store avatar: %w", err)
	}
	url := s.Store.URL(key)
	prev, err := s.Users.SwapAvatar(ctx, userID, &url)
	if err != nil {
		s.cleanup(key)
		return nil, userErr(err)
	}
	s.deletePrevious(prev, key)
	return s.Users.GetByID(ctx, userID)
}

// Delete удаляет аватар (идемпотентно) и возвращает профиль с avatar_url = null.
func (s *Service) Delete(ctx context.Context, userID uuid.UUID) (*userdomain.User, error) {
	prev, err := s.Users.SwapAvatar(ctx, userID, nil)
	if err != nil {
		return nil, userErr(err)
	}
	s.deletePrevious(prev, "")
	return s.Users.GetByID(ctx, userID)
}

// userErr: пользователя с валидным токеном больше нет - для клиента это «не авторизован» (как в Me).
func userErr(err error) error {
	if errors.Is(err, userdomain.ErrNotFound) {
		return authdomain.ErrUnauthorized
	}
	return err
}

// deletePrevious удаляет объект по прежнему адресу, если он принадлежит этому хранилищу и это не keep.
func (s *Service) deletePrevious(prev *string, keep string) {
	if prev == nil {
		return
	}
	key, ok := s.Store.KeyFromURL(*prev)
	if !ok || key == keep {
		return
	}
	s.cleanup(key)
}

// cleanup удаляет объект «по возможности»: отдельный контекст, чтобы отмена запроса не оставила мусор.
func (s *Service) cleanup(key string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.Store.Delete(ctx, key); err != nil {
		s.Log.Warn("avatar: cannot delete object", "key", key, "error", err)
	}
}
