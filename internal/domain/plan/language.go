package plan

import (
	"fmt"
	"strings"
)

// DefaultLanguage is what a plan falls back to when the agent does not say
const DefaultLanguage = "en"

const maxLanguageLen = 35

// NormalizeLanguage accepts a BCP 47 tag and returns it lowercased.
func NormalizeLanguage(raw string) (string, error) {
	tag := strings.ToLower(strings.TrimSpace(raw))
	if tag == "" {
		return DefaultLanguage, nil
	}
	if len(tag) > maxLanguageLen {
		return "", newFieldError("language", fmt.Sprintf("must be at most %d characters", maxLanguageLen), nil)
	}

	for _, subtag := range strings.Split(tag, "-") {
		if subtag == "" {
			return "", newFieldError("language", `must be a BCP 47 tag such as "en" or "es-419"`, nil)
		}
		for _, r := range subtag {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
				return "", newFieldError("language", `must be a BCP 47 tag such as "en" or "es-419"`, nil)
			}
		}
	}

	if first := strings.Split(tag, "-")[0]; len(first) < 2 || len(first) > 8 {
		return "", newFieldError("language", `must start with a language subtag such as "en" or "es"`, nil)
	}

	return tag, nil
}
