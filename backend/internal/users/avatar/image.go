package avatar

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // декодер PNG для image.Decode

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // декодер WebP для image.Decode

	"subscriptions_analyze/internal/platform/validation"
)

const (
	// MaxFileBytes - предел размера загружаемого файла (2 МБ).
	MaxFileBytes = 2 << 20
	// Size - сторона итогового квадрата в пикселях.
	Size = 512
	// MinSide - минимальная сторона исходного изображения.
	MinSide = 32
	// MaxPixels - предел разрешения исходника (защита от «бомб декомпрессии»: маленький PNG на десятки
	// гигапикселей). 25 Мп покрывают снимок любой камеры телефона.
	MaxPixels = 25_000_000
	// JPEGQuality - качество итогового JPEG (512x512 при 85 весит обычно 30-80 КБ).
	JPEGQuality = 85
)

// sniff определяет формат по содержимому файла (имя и Content-Type клиента не учитываются).
// supported=true только для JPEG, PNG и WebP; пустой kind - содержимое не похоже на изображение.
func sniff(b []byte) (kind string, supported bool) {
	switch {
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "jpeg", true
	case len(b) >= 8 && string(b[:8]) == "\x89PNG\r\n\x1a\n":
		return "png", true
	case len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "webp", true
	case len(b) >= 6 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a"):
		return "gif", false
	case len(b) >= 2 && string(b[:2]) == "BM":
		return "bmp", false
	case len(b) >= 4 && (string(b[:4]) == "II*\x00" || string(b[:4]) == "MM\x00*"):
		return "tiff", false
	case len(b) >= 4 && (string(b[:4]) == "\x00\x00\x01\x00" || string(b[:4]) == "\x00\x00\x02\x00"):
		return "ico", false
	case len(b) >= 12 && string(b[4:8]) == "ftyp":
		switch string(b[8:12]) {
		case "heic", "heix", "hevc", "hevx", "heim", "heis", "mif1", "msf1", "avif", "avis":
			return "heif", false
		}
	}
	t := bytes.TrimLeft(b, "\xef\xbb\xbf \t\r\n")
	if bytes.HasPrefix(t, []byte("<svg")) || (bytes.HasPrefix(t, []byte("<?xml")) && bytes.Contains(t, []byte("<svg"))) {
		return "svg", false
	}
	return "", false
}

// Process проверяет файл по содержимому и превращает его в аватар: квадрат по центру, масштаб до Size x Size,
// прозрачность заливается белым, EXIF-поворот применяется, все метаданные отбрасываются, результат - JPEG.
//
// Ошибки: ErrTooLarge, ErrUnsupportedType, либо ошибка валидации поля file (пустой/не изображение/повреждён/мал).
func Process(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, validation.New("file", "файл пустой")
	}
	if len(data) > MaxFileBytes {
		return nil, ErrTooLarge
	}
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	kind, supported := sniff(head)
	switch {
	case kind == "":
		return nil, validation.New("file", "файл не является изображением")
	case !supported:
		return nil, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, validation.New("file", "не удалось прочитать изображение: файл повреждён")
	}
	if cfg.Width < MinSide || cfg.Height < MinSide {
		return nil, validation.New("file", fmt.Sprintf("изображение слишком маленькое: минимум %dx%d", MinSide, MinSide))
	}
	if int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
		return nil, ErrTooLarge
	}

	img, err := safeDecode(data)
	if err != nil {
		return nil, validation.New("file", "не удалось прочитать изображение: файл повреждён")
	}

	dst := squareThumbnail(img)
	if kind == "jpeg" {
		dst = orient(dst, exifOrientation(data))
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: JPEGQuality}); err != nil {
		return nil, fmt.Errorf("encode avatar: %w", err)
	}
	return out.Bytes(), nil
}

// safeDecode декодирует изображение; паника декодера превращается в ошибку.
func safeDecode(data []byte) (img image.Image, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("decoder panic: %v", r)
		}
	}()
	img, _, err = image.Decode(bytes.NewReader(data))
	return img, err
}

// squareThumbnail вырезает центральный квадрат и масштабирует его до Size x Size поверх белого фона.
func squareThumbnail(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := min(w, h)
	x0, y0 := b.Min.X+(w-side)/2, b.Min.Y+(h-side)/2
	srcRect := image.Rect(x0, y0, x0+side, y0+side)

	dst := image.NewRGBA(image.Rect(0, 0, Size, Size))
	xdraw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, xdraw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, srcRect, xdraw.Over, nil)
	return dst
}

// orient применяет EXIF-ориентацию o (1-8) к квадратному изображению. Поворот после обрезки эквивалентен
// обрезке повёрнутого исходника: центральный квадрат при повороте переходит в центральный квадрат.
func orient(src *image.RGBA, o int) *image.RGBA {
	if o < 2 || o > 8 {
		return src
	}
	n := src.Bounds().Dx()
	dst := image.NewRGBA(src.Bounds())
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var sx, sy int
			switch o {
			case 2: // зеркально по горизонтали
				sx, sy = n-1-x, y
			case 3: // поворот на 180°
				sx, sy = n-1-x, n-1-y
			case 4: // зеркально по вертикали
				sx, sy = x, n-1-y
			case 5: // транспонирование
				sx, sy = y, x
			case 6: // повернуть на 90° по часовой стрелке
				sx, sy = y, n-1-x
			case 7: // транспонирование по побочной диагонали
				sx, sy = n-1-y, n-1-x
			case 8: // повернуть на 90° против часовой стрелки
				sx, sy = n-1-y, x
			}
			si, di := src.PixOffset(sx, sy), dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
	return dst
}
