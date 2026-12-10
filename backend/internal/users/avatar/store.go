package avatar

import (
	"context"
	"errors"
	"strings"
)

// CacheControl - заголовок кэширования объектов аватаров. Каждая загрузка получает новый уникальный ключ,
// поэтому объект неизменяем и CDN/клиент могут кэшировать его на год без инвалидации.
const CacheControl = "public, max-age=31536000, immutable"

// Store - хранилище файлов аватаров.
type Store interface {
	// Put сохраняет объект под ключом (перезапись допустима).
	Put(ctx context.Context, key string, data []byte, contentType string) error
	// Delete удаляет объект; отсутствие объекта не ошибка.
	Delete(ctx context.Context, key string) error
	// URL - публичный адрес объекта (то, что попадает в avatar_url).
	URL(key string) string
	// KeyFromURL возвращает ключ, если url указывает на объект этого хранилища (query игнорируется).
	KeyFromURL(url string) (key string, ok bool)
}

var errBadKey = errors.New("avatar: invalid storage key")

// checkKey запрещает ключи, способные выйти за пределы хранилища.
func checkKey(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "\\") || strings.ContainsRune(key, 0) {
		return errBadKey
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return errBadKey
		}
	}
	return nil
}

// keyFromPublicURL убирает base (без хвостового /) и query/fragment из url.
func keyFromPublicURL(base, url string) (string, bool) {
	if i := strings.IndexAny(url, "?#"); i >= 0 {
		url = url[:i]
	}
	prefix := strings.TrimRight(base, "/") + "/"
	if !strings.HasPrefix(url, prefix) {
		return "", false
	}
	key := strings.TrimPrefix(url, prefix)
	if checkKey(key) != nil {
		return "", false
	}
	return key, true
}
