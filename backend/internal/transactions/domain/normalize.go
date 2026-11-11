package domain

import (
	"regexp"
	"strings"
	"unicode"
)

// domainSuffixRe — «технические» суффиксы доменов в названиях получателей: NETFLIX.COM, Okko.tv.
var domainSuffixRe = regexp.MustCompile(`\.(com|net|org|io|tv|app|co|ru|su|me|ai|рф)\b`)

// NormalizeMerchantName приводит название получателя к виду для сравнения: нижний регистр,
// без доменных суффиксов (.com, .tv ...), любая пунктуация и спецсимволы заменены пробелами,
// пробелы схлопнуты. «NETFLIX.COM», «Netflix.com» и «netflix» дают «netflix».
// Это нормализация «по форме»: слияние вариантов вроде «NETFLIX.COM AMSTERDAM» - задача детектора.
func NormalizeMerchantName(name string) string {
	s := domainSuffixRe.ReplaceAllString(strings.ToLower(name), " ")
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return ' '
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
