package naming

import (
	"regexp"
	"strings"
)

var (
	identifierPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	upperPattern      = regexp.MustCompile(`[A-Z]`)
)

func Words(identifier string) []string {
	identifier = strings.ReplaceAll(identifier, "-", "_")
	identifier = strings.ReplaceAll(identifier, " ", "_")
	parts := strings.Split(identifier, "_")

	var words []string

	for _, part := range parts {
		words = append(words, splitCamel(part)...)
	}

	return words
}

func splitCamel(part string) []string {
	runes := []rune(part)
	if len(runes) == 0 {
		return nil
	}

	var words []string

	start := 0

	for i := 1; i < len(runes); i++ {
		if !isBoundary(runes, i) {
			continue
		}

		words = append(words, string(runes[start:i]))
		start = i
	}

	return append(words, string(runes[start:]))
}

func isBoundary(runes []rune, i int) bool {
	current := runes[i]
	previous := runes[i-1]

	if !upperPattern.MatchString(string(current)) {
		return false
	}

	if upperPattern.MatchString(string(previous)) {
		return i+1 < len(runes) && !upperPattern.MatchString(string(runes[i+1]))
	}

	return true
}

func Kebab(identifier string) string {
	return strings.ToLower(strings.Join(Words(identifier), "-"))
}

func Snake(identifier string) string {
	return strings.ToLower(strings.Join(Words(identifier), "_"))
}

func Title(identifier string) string {
	words := Words(identifier)

	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}

	return strings.Join(words, " ")
}

func Sentence(identifier string) string {
	words := Words(identifier)

	for i, word := range words {
		if i == 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]

			continue
		}

		words[i] = lowercase(word)
	}

	return strings.Join(words, " ")
}

func lowercase(word string) string {
	return strings.ToLower(word[:1]) + word[1:]
}

func IsSnake(identifier string) bool {
	return identifierPattern.MatchString(identifier)
}

func LowerFirst(word string) string {
	if word == "" {
		return ""
	}

	return strings.ToLower(word[:1]) + word[1:]
}
