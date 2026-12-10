// Package avatar - загрузка и хранение иконки пользователя: проверка файла по содержимому, перекодирование
// в квадрат 512x512 (JPEG), хранилище за интерфейсом Store (S3-совместимое и локальный диск для разработки).
package avatar

import "errors"

var (
	// ErrTooLarge - файл больше MaxFileBytes или изображение с слишком большим разрешением (413 FILE_TOO_LARGE).
	ErrTooLarge = errors.New("avatar: file too large")
	// ErrUnsupportedType - распознанный формат, который не принимается: GIF, BMP, TIFF, SVG, HEIC/AVIF
	// и т. п. (415 UNSUPPORTED_FILE_TYPE). Файл неизвестного формата - это ошибка валидации (400, details.file).
	ErrUnsupportedType = errors.New("avatar: unsupported file type")
)
