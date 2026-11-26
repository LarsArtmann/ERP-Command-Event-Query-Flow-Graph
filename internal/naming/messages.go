package naming

import "strings"

var smallWords = map[string]bool{
	"to": true, "for": true, "from": true, "by": true, "at": true, "of": true,
	"with": true, "in": true, "on": true, "and": true, "or": true, "the": true, "a": true, "as": true,
}

func Phrase(words []string) string {
	result := make([]string, 0, len(words))

	for i, word := range words {
		if i > 0 && smallWords[strings.ToLower(word)] {
			result = append(result, strings.ToLower(word))

			continue
		}

		result = append(result, strings.ToUpper(word[:1])+word[1:])
	}

	return strings.Join(result, " ")
}

func MessageTitle(kind, id string) string {
	namespace, name, ok := strings.Cut(id, ".")
	if !ok {
		return Title(id)
	}

	if kind == "event" {
		return Title(namespace) + " " + Title(name)
	}

	verb, rest, _ := strings.Cut(name, "_")
	words := append([]string{verb}, Words(namespace)...)

	if rest != "" {
		words = append(words, Words(rest)...)
	}

	return Phrase(words)
}
