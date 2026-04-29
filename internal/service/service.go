package service

import (
	"errors"
	"strings"

	"github.com/danilov-go/go-morse-web-service/pkg/morse"
)

// ConvertMorse — универсальная функция для работы с кодом Морзе
func ConvertMorse(str string) (string, error) {
	if strings.ContainsAny(str, ".-") {
		strConvert := morse.ToText(str)
		if strConvert == "" {
			return "", errors.New("Ошибка конвертации")

		}
		return strConvert, nil
	}
	strConvert := morse.ToMorse(str)
	if strConvert == "" {
		return "", errors.New("Ошибка конвертации")

	}
	return strConvert, nil
}
