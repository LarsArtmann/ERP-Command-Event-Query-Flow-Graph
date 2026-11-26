package vocabulary

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/go-faster/yaml"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
)

type file struct {
	Regular   []string          `yaml:"regular"`
	Doubled   []string          `yaml:"doubled"`
	Irregular map[string]string `yaml:"irregular"`
	Reads     []string          `yaml:"reads"`
}

type Lexicon struct {
	Actions map[string]string
	Pasts   map[string]string
	Reads   map[string]bool
}

func Load(path string) (Lexicon, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Lexicon{}, fmt.Errorf("read vocabulary %s: %w", path, err)
	}

	var content file

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&content); err != nil {
		return Lexicon{}, fmt.Errorf("parse vocabulary %s: %w", path, err)
	}

	lexicon, err := New(content)
	if err != nil {
		return Lexicon{}, fmt.Errorf("invalid vocabulary %s: %w", path, err)
	}

	return lexicon, nil
}

func New(content file) (Lexicon, error) {
	var errs []error

	lexicon := Lexicon{
		Actions: map[string]string{},
		Pasts:   map[string]string{},
		Reads:   map[string]bool{},
	}

	for _, verb := range content.Regular {
		errs = append(errs, lexicon.add(verb, regularPast(verb), "regular")...)
	}

	for _, verb := range content.Doubled {
		errs = append(errs, lexicon.add(verb, doubledPast(verb), "doubled")...)
	}

	for verb, past := range content.Irregular {
		errs = append(errs, lexicon.add(verb, past, "irregular")...)
	}

	for _, verb := range content.Reads {
		if !naming.IsSnake(verb) {
			errs = append(errs, fmt.Errorf("read verb %q is not a lowercase snake word", verb))
		}

		if _, isAction := lexicon.Actions[verb]; isAction {
			errs = append(errs, fmt.Errorf("read verb %q is also an action verb: a verb either reads or changes state", verb))
		}

		if lexicon.Reads[verb] {
			errs = append(errs, fmt.Errorf("duplicate read verb %q", verb))
		}

		lexicon.Reads[verb] = true
	}

	if len(lexicon.Actions) == 0 {
		errs = append(errs, errors.New("no action verbs"))
	}

	if len(lexicon.Reads) == 0 {
		errs = append(errs, errors.New("no read verbs"))
	}

	return lexicon, errors.Join(errs...)
}

func (l *Lexicon) add(verb, past, category string) []error {
	var errs []error

	if !naming.IsSnake(verb) || !naming.IsSnake(past) {
		return []error{fmt.Errorf("%s verb %q with past %q: both must be lowercase snake words", category, verb, past)}
	}

	if _, exists := l.Actions[verb]; exists {
		errs = append(errs, fmt.Errorf("duplicate action verb %q", verb))
	}

	if owner, taken := l.Pasts[past]; taken && owner != verb {
		errs = append(errs, fmt.Errorf("past %q of %q is already the past of %q", past, verb, owner))
	}

	l.Actions[verb] = past
	l.Pasts[past] = verb

	return errs
}

func regularPast(verb string) string {
	last := verb[len(verb)-1]

	switch {
	case last == 'e':
		return verb + "d"
	case last == 'y' && isConsonant(verb[len(verb)-2]):
		return verb[:len(verb)-1] + "ied"
	default:
		return verb + "ed"
	}
}

func doubledPast(verb string) string {
	return verb + verb[len(verb)-1:] + "ed"
}

func isConsonant(letter byte) bool {
	return !slices.Contains([]byte{'a', 'e', 'i', 'o', 'u'}, letter)
}

func (l Lexicon) Past(verb string) (string, bool) {
	past, ok := l.Actions[verb]

	return past, ok
}

func (l Lexicon) IsAction(verb string) bool {
	_, ok := l.Actions[verb]

	return ok
}

func (l Lexicon) IsPast(word string) bool {
	_, ok := l.Pasts[word]

	return ok
}

func (l Lexicon) IsRead(verb string) bool {
	return l.Reads[verb]
}

func (l Lexicon) BaseOfPast(word string) (string, bool) {
	base, ok := l.Pasts[word]

	return base, ok
}

func Split(messageID string) (namespace, name string, ok bool) {
	namespace, name, ok = strings.Cut(messageID, ".")
	if !ok || namespace == "" || name == "" || strings.Contains(name, ".") {
		return "", "", false
	}

	return namespace, name, true
}
