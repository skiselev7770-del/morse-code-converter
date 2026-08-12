package service

import (
	"fmt"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("пустые данные")
	}

	isMorse := true
	hasDotOrDash := false

	for _, ch := range input {
		switch ch {
		case '.', '-', ' ':
			if ch == '.' || ch == '-' {
				hasDotOrDash = true
			}
		default:
			isMorse = false
		}
	}

	if isMorse && hasDotOrDash {
		result := morse.ToText(input)
		if result == "" {
			return "", fmt.Errorf("не удалось декодировать код Морзе")
		}
		return result, nil
	}

	result := morse.ToMorse(input)
	if result == "" {
		return "", fmt.Errorf("не удалось закодировать текст в код Морзе")
	}
	return result, nil
}
