package service

import (
	"strings"
	"time"
)

// NormalizeDate takes "dd-mm-yyyy", optionally prefixed with "*" and returns "yyyy-mm-dd".
func NormalizeDate(raw string) (string, error) {
	s := strings.TrimSpace(strings.TrimPrefix(raw, "*"))
	// Accept "dd-mm-yyyy"
	t, err := time.Parse("02-01-2006", s)
	if err != nil {
		return "", err
	}
	return t.Format("2006-01-02"), nil
}

// LocationLabel converts "los_angeles-usa" -> "Los Angeles, USA"
// and "dunedin-new_zealand" -> "Dunedin, New Zealand".
func LocationLabel(slug string) string {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return ""
	}
	parts := strings.Split(slug, "-")
	if len(parts) < 2 {
		// best effort: title-case underscores
		return TitleCase(strings.ReplaceAll(slug, "_", " "))
	}
	countrySlug := parts[len(parts)-1]
	citySlug := strings.Join(parts[:len(parts)-1], "-")

	city := TitleCase(strings.ReplaceAll(citySlug, "_", " "))
	country := CountryLabel(countrySlug)

	return city + ", " + country
}

// CountryLabel converts country slugs to readable names.
// Examples: "usa" -> "USA", "uk" -> "UK", "new_zealand" -> "New Zealand", "brasil" -> "Brazil".
func CountryLabel(slug string) string {
	s := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(slug), "_", " "))

	// Special cases & overrides
	switch s {
	case "usa", "uk", "uae":
		return strings.ToUpper(s)
	case "brasil":
		return "Brazil"
	}

	// Title-case by default
	return TitleCase(s)
}

func TitleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) == 0 {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
	}
	return strings.Join(words, " ")
}
