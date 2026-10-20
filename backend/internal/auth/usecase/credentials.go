package usecase

import (
	_ "embed"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	maxEmailLen         = 254
	minPasswordRunes    = 8
	maxPasswordRunes    = 128
	maxDisplayNameRunes = 100
)

//go:embed common_passwords.txt
var commonPasswordsRaw string

var commonPasswords = func() map[string]struct{} {
	m := map[string]struct{}{}
	for _, l := range strings.Split(commonPasswordsRaw, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			m[l] = struct{}{}
		}
	}
	return m
}()

// NormalizeEmail: trim, lower, разбор net/mail, длина ≤ 254. Адрес хранится в нижнем регистре.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", errors.New("обязательное поле")
	}
	if len(s) > maxEmailLen {
		return "", errors.New("слишком длинный адрес (максимум 254 символа)")
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || strings.ContainsAny(s, " <>") {
		return "", errors.New("некорректный адрес электронной почты")
	}
	return s, nil
}

// NormalizePassword приводит пароль к NFKC (на ней считаются длина и хеш).
func NormalizePassword(s string) string { return norm.NFKC.String(s) }

// CheckLoginPassword — при входе проверяется только «не пусто и не длиннее 128».
func CheckLoginPassword(normalized string) error {
	if normalized == "" {
		return errors.New("обязательное поле")
	}
	if utf8.RuneCountInString(normalized) > maxPasswordRunes {
		return errors.New("слишком длинный пароль (максимум 128 символов)")
	}
	return nil
}

// CheckNewPassword — политика нового пароля: 8–128 символов (по рунам), без требований сложности,
// не из списка самых распространённых паролей.
func CheckNewPassword(normalized string) error {
	n := utf8.RuneCountInString(normalized)
	switch {
	case n < minPasswordRunes:
		return errors.New("пароль слишком короткий (минимум 8 символов)")
	case n > maxPasswordRunes:
		return errors.New("слишком длинный пароль (максимум 128 символов)")
	}
	if _, bad := commonPasswords[strings.ToLower(normalized)]; bad {
		return errors.New("слишком распространённый пароль")
	}
	return nil
}

func normalizeDisplayName(p *string) (*string, error) {
	if p == nil {
		return nil, nil
	}
	s := strings.TrimSpace(*p)
	if s == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(s) > maxDisplayNameRunes {
		return nil, errors.New("слишком длинное имя (максимум 100 символов)")
	}
	return &s, nil
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

func stringsTrimLower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
