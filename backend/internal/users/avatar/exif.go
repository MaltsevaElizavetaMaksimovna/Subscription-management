package avatar

import "encoding/binary"

// exifOrientation читает EXIF-ориентацию (1-8) из JPEG; 1 - если EXIF нет или он повреждён.
// Фото с камеры телефона хранятся «повёрнутыми» и содержат тег ориентации; при перекодировании метаданные
// отбрасываются, поэтому поворот нужно применить к пикселям, иначе аватар окажется боком.
func exifOrientation(b []byte) int {
	if len(b) < 4 || b[0] != 0xFF || b[1] != 0xD8 {
		return 1
	}
	i := 2
	for i+4 <= len(b) {
		if b[i] != 0xFF {
			return 1
		}
		m := b[i+1]
		switch {
		case m == 0xFF: // заполнитель между маркерами
			i++
			continue
		case m == 0xD8 || m == 0x01 || (m >= 0xD0 && m <= 0xD7): // маркеры без длины
			i += 2
			continue
		case m == 0xDA || m == 0xD9: // данные изображения / конец: заголовки закончились
			return 1
		}
		l := int(b[i+2])<<8 | int(b[i+3])
		if l < 2 || i+2+l > len(b) {
			return 1
		}
		if m == 0xE1 {
			if o := parseExifOrientation(b[i+4 : i+2+l]); o != 0 {
				return o
			}
		}
		i += 2 + l
	}
	return 1
}

// parseExifOrientation разбирает сегмент APP1 ("Exif\0\0" + TIFF); 0 - тега нет.
func parseExifOrientation(seg []byte) int {
	if len(seg) < 14 || string(seg[:6]) != "Exif\x00\x00" {
		return 0
	}
	t := seg[6:]
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 0
	}
	if bo.Uint16(t[2:4]) != 42 {
		return 0
	}
	off := int(bo.Uint32(t[4:8]))
	if off < 8 || off+2 > len(t) {
		return 0
	}
	n := int(bo.Uint16(t[off : off+2]))
	p := off + 2
	for k := 0; k < n; k++ {
		if p+12 > len(t) {
			return 0
		}
		if bo.Uint16(t[p:]) == 0x0112 { // Orientation
			typ, cnt := bo.Uint16(t[p+2:]), bo.Uint32(t[p+4:])
			if typ == 3 && cnt == 1 { // SHORT x 1
				if v := int(bo.Uint16(t[p+8:])); v >= 1 && v <= 8 {
					return v
				}
			}
			return 0
		}
		p += 12
	}
	return 0
}
