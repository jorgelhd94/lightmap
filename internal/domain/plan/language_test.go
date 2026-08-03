package plan

import "testing"

func TestNormalizeLanguageAccepts(t *testing.T) {
	cases := map[string]string{
		"":           DefaultLanguage,
		"  ":         DefaultLanguage,
		"es":         "es",
		"ES":         "es",
		" pt-BR ":    "pt-br",
		"es-419":     "es-419",
		"zh-Hant":    "zh-hant",
		"en-US":      "en-us",
		"sr-Latn":    "sr-latn",
		"de-DE-1996": "de-de-1996",
	}

	for input, want := range cases {
		got, err := NormalizeLanguage(input)
		if err != nil {
			t.Errorf("NormalizeLanguage(%q) returned %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeLanguageRejects(t *testing.T) {
	// Anything that could not sit safely in an HTML lang attribute, plus tags
	// with no language subtag to start from.
	cases := []string{
		"e",
		"en_US",
		"en-",
		"-en",
		"en--us",
		`en" onload="alert(1)`,
		"español",
		"a-very-long-tag-that-nobody-would-ever-write-on-purpose",
	}

	for _, input := range cases {
		if got, err := NormalizeLanguage(input); err == nil {
			t.Errorf("NormalizeLanguage(%q) = %q, want an error", input, got)
		}
	}
}
