package detector

import "strings"

// cyrToLat - упрощённая транслитерация кириллицы (близко к тому, как бренды пишут латиницей).
var cyrToLat = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh", 'з': "z", 'и': "i",
	'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t",
	'у': "u", 'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "", 'ы': "y",
	'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

// translit переводит кириллические буквы строки в латиницу, остальные символы оставляет как есть.
// «яндекс» -> «yandex» (сочетание «кс» передаётся как «x», как в написании бренда).
func translit(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if lat, ok := cyrToLat[r]; ok {
			b.WriteString(lat)
		} else {
			b.WriteRune(r)
		}
	}
	return strings.ReplaceAll(b.String(), "ks", "x")
}

// hasCyrillic - есть ли в строке кириллические буквы.
func hasCyrillic(s string) bool {
	for _, r := range strings.ToLower(s) {
		if _, ok := cyrToLat[r]; ok {
			return true
		}
	}
	return false
}
