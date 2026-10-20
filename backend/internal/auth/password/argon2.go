package password

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	"subscriptions_analyze/internal/auth/domain"
)

const (
	saltLen = 16
	keyLen  = 32

	// Верхние границы параметров, принимаемых из сохранённого хеша (защита от DoS испорченными данными)
	maxMemoryKiB = 1 << 20
	maxTime      = 20
)

// Строка не является корректным PHC-хешем argon2id
var ErrMalformedHash = errors.New("password: malformed argon2id hash")

// Params - параметры Argon2id
type Params struct {
	MemoryKiB uint32
	Time      uint32
	Threads   uint8
}

// Hasher реализует domain.PasswordHasher. Число одновременных хеширований ограничено
// семафором: если слот не освободился за queueWait — возвращается *domain.BusyError (HTTP 503).
type Hasher struct {
	params    Params
	sem       chan struct{}
	queueWait time.Duration
	dummy     string
}

var _ domain.PasswordHasher = (*Hasher)(nil)

// Создаёт хешер. concurrency <= 0 недопустим (вызывающий подставляет число CPU)
func NewHasher(p Params, concurrency int, queueWait time.Duration) (*Hasher, error) {
	if concurrency < 1 {
		return nil, errors.New("password: concurrency must be >= 1")
	}
	h := &Hasher{params: p, sem: make(chan struct{}, concurrency), queueWait: queueWait}

	// Фиктивный хеш считаем один раз при старте (с актуальными параметрами).
	random := make([]byte, 24)
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	d, err := h.hash(base64.RawStdEncoding.EncodeToString(random))
	if err != nil {
		return nil, err
	}
	h.dummy = d
	return h, nil
}

func (h *Hasher) acquire(ctx context.Context) (release func(), err error) {
	timer := time.NewTimer(h.queueWait)
	defer timer.Stop()
	select {
	case h.sem <- struct{}{}:
		return func() { <-h.sem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, &domain.BusyError{RetryAfter: time.Second}
	}
}

func (h *Hasher) hash(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password: read salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, h.params.Time, h.params.MemoryKiB, h.params.Threads, keyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		h.params.MemoryKiB, h.params.Time, h.params.Threads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// Hash возвращает PHC-строку
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	release, err := h.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	return h.hash(password)
}

// Verify сравнивает пароль с PHC-строкой в постоянное время.
func (h *Hasher) Verify(ctx context.Context, password, encoded string) (bool, bool, error) {
	p, salt, want, err := parse(encoded)
	if err != nil {
		return false, false, err
	}
	release, err := h.acquire(ctx)
	if err != nil {
		return false, false, err
	}
	defer release()

	got := argon2.IDKey([]byte(password), salt, p.Time, p.MemoryKiB, p.Threads, uint32(len(want)))
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return false, false, nil
	}
	return true, h.weaker(p), nil
}

// VerifyDummy тратит столько же времени, сколько реальная проверка, и ничего не возвращает.
func (h *Hasher) VerifyDummy(ctx context.Context, password string) error {
	_, _, err := h.Verify(ctx, password, h.dummy)
	return err
}

func (h *Hasher) weaker(p Params) bool {
	return p.MemoryKiB < h.params.MemoryKiB || p.Time < h.params.Time || p.Threads < h.params.Threads
}

func parse(encoded string) (p Params, salt, key []byte, err error) {
	parts := strings.Split(encoded, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, key
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return p, nil, nil, ErrMalformedHash
	}
	if parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return p, nil, nil, ErrMalformedHash
	}
	var m, t, th uint64
	for _, kv := range strings.Split(parts[3], ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return p, nil, nil, ErrMalformedHash
		}
		n, perr := strconv.ParseUint(v, 10, 32)
		if perr != nil {
			return p, nil, nil, ErrMalformedHash
		}
		switch k {
		case "m":
			m = n
		case "t":
			t = n
		case "p":
			th = n
		default:
			return p, nil, nil, ErrMalformedHash
		}
	}
	if m < 8 || m > maxMemoryKiB || t < 1 || t > maxTime || th < 1 || th > 255 {
		return p, nil, nil, ErrMalformedHash
	}
	if salt, err = base64.RawStdEncoding.DecodeString(parts[4]); err != nil || len(salt) == 0 {
		return p, nil, nil, ErrMalformedHash
	}
	if key, err = base64.RawStdEncoding.DecodeString(parts[5]); err != nil || len(key) == 0 {
		return p, nil, nil, ErrMalformedHash
	}
	return Params{MemoryKiB: uint32(m), Time: uint32(t), Threads: uint8(th)}, salt, key, nil
}
