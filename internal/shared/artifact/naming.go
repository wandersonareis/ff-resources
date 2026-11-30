package formatters

import (
	"fmt"
	"strings"
)

func LanguagePairSuffix(source, target string) (string, error) {
	source = strings.ToLower(strings.TrimSpace(source))
	target = strings.ToLower(strings.TrimSpace(target))
	if err := validateLanguageCode(source); err != nil {
		return "", fmt.Errorf("source inválido: %w", err)
	}
	if err := validateLanguageCode(target); err != nil {
		return "", fmt.Errorf("target inválido: %w", err)
	}
	if source == target {
		return "", fmt.Errorf("source e target são o mesmo idioma (%q)", source)
	}
	return "_" + strings.ToUpper(source) + "_" + strings.ToUpper(target), nil
}

func validateLanguageCode(code string) error {
	if len(code) != 2 {
		return fmt.Errorf("use um código de 2 letras, recebeu %q", code)
	}
	for _, r := range code {
		if r < 'a' || r > 'z' {
			return fmt.Errorf("código %q deve conter apenas letras ASCII", code)
		}
	}
	return nil
}
