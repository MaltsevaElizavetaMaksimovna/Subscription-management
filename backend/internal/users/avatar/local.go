package avatar

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// LocalStore хранит аватары на диске. Только для разработки и одиночных экземпляров: при нескольких
// репликах файлы должны лежать в общем хранилище (S3).
type LocalStore struct {
	Dir     string // каталог на диске
	BaseURL string // публичный адрес каталога, например http://localhost:8080/media
}

var _ Store = (*LocalStore)(nil)

func (s *LocalStore) path(key string) (string, error) {
	if err := checkKey(key); err != nil {
		return "", err
	}
	return filepath.Join(s.Dir, filepath.FromSlash(key)), nil
}

// Put пишет файл атомарно: во временный файл рядом, затем переименование.
func (s *LocalStore) Put(_ context.Context, key string, data []byte, _ string) (retErr error) {
	p, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(p), ".upload-*")
	if err != nil {
		return err
	}

	defer func() {
		if err := os.Remove(tmp.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			retErr = errors.Join(retErr, err)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		if closeErr := tmp.Close(); closeErr != nil {
			return errors.Join(err, closeErr)
		}
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), p)
}

func (s *LocalStore) Delete(_ context.Context, key string) error {
	p, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Dir(p)) // пустой каталог пользователя убираем, непустой Remove не тронет
	return nil
}

func (s *LocalStore) URL(key string) string { return strings.TrimRight(s.BaseURL, "/") + "/" + key }

func (s *LocalStore) KeyFromURL(url string) (string, bool) { return keyFromPublicURL(s.BaseURL, url) }

// Handler раздаёт файлы каталога (монтируется на /media): только GET/HEAD, без листинга каталогов,
// с долгим кэшем и запретом MIME-сниффинга.
func (s *LocalStore) Handler() http.Handler {
	files := http.FileServer(noDirFS{http.Dir(s.Dir)})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", CacheControl)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
}

// noDirFS запрещает листинг каталогов: каталог выглядит как отсутствующий файл.
type noDirFS struct{ fs http.FileSystem }

func (n noDirFS) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}

	st, err := f.Stat()
	if err != nil {
		if closeErr := f.Close(); closeErr != nil {
			return nil, errors.Join(err, closeErr)
		}
		return nil, err
	}

	if st.IsDir() {
		if err := f.Close(); err != nil {
			return nil, errors.Join(
				fmt.Errorf("%w: directory listing disabled", fs.ErrNotExist),
				err,
			)
		}
		return nil, fmt.Errorf("%w: directory listing disabled", fs.ErrNotExist)
	}

	return f, nil
}
