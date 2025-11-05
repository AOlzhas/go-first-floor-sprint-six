package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// AutoConvert определяет формат входной строки (Морзе или обычный текст),
// затем конвертирует её в противоположное представление.
// Возвращает результат или ошибку для пустого ввода.
func AutoConvert(input string) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", errors.New("empty input")
	}

	if looksLikeMorse(s) {
		// код Морзе -> текст (русский алфавит)
		return morse.ToText(s), nil
	}

	// текст -> код Морзе
	return morse.ToMorse(s), nil
}

// looksLikeMorse — простая эвристика определения Морзе.
// Допустимы только символы: точка, дефис, слэш, пробельные (включая \n, \t).
// Должна встречаться хотя бы одна точка или дефис, иначе считаем это текстом.
func looksLikeMorse(s string) bool {
	hasDotOrDash := false

	for _, r := range s {
		switch r {
		case '.', '-', '/', ' ':
			if r == '.' || r == '-' {
				hasDotOrDash = true
			}
			continue
		default:
			if unicode.IsSpace(r) { // \n, \t и т.п.
				continue
			}
			// Любой другой символ — не Морзе.
			return false
		}
	}

	return hasDotOrDash
}
