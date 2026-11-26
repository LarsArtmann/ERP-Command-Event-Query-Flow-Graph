package compile

import (
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/vocabulary"
)

type messagePlace struct {
	file string
	line int
}

func (c *compiler) checkNames() {
	places := c.messagePlaces()

	for ref, message := range c.messages {
		c.checkMessageName(ref, message.ID, places[ref])
	}

	c.checkNamespaceOwners()
	c.checkFactPairing()
	c.checkCrossKindIds()
}

func (c *compiler) checkMessageName(ref model.Ref, id string, place messagePlace) {
	namespace, name, ok := vocabulary.Split(id)

	if !ok || !naming.IsSnake(namespace) || !naming.IsSnake(name) {
		c.report.Hint("N33", place.file, place.line,
			"Use lowercase words joined by underscores and exactly one dot, for example order.line_added",
			"%s id %q is not <namespace>.<name>", ref.Kind, id)

		return
	}

	words := strings.Split(name, "_")

	switch ref.Kind {
	case model.KindCommand:
		if !c.input.Lexicon.IsAction(words[0]) {
			c.report.Hint("N30", place.file, place.line,
				"A command is an action: start it with an action verb of model/vocabulary.yaml, for example order.place",
				"command %s does not start with an action verb (%q)", id, words[0])
		}
	case model.KindEvent:
		last := words[len(words)-1]

		if !c.input.Lexicon.IsPast(last) {
			c.report.Hint("N31", place.file, place.line,
				"An event is a fact that an action happened: end it with a past participle of model/vocabulary.yaml, for example order.placed",
				"event %s does not end with a past participle (%q)", id, last)
		}
	case model.KindQuery:
		if !c.input.Lexicon.IsRead(words[0]) {
			c.report.Hint("N32", place.file, place.line,
				"A query only reads: start it with a read verb of model/vocabulary.yaml, for example order.get",
				"query %s does not start with a read verb (%q)", id, words[0])
		}
	}
}

func (c *compiler) checkNamespaceOwners() {
	for _, id := range c.order {
		state := c.services[id]
		seen := map[string]string{}

		for _, decision := range state.decisions {
			rememberNamespace(seen, decision.Command)
			seenIn(seen, decision.Events)
		}

		seenIn(seen, recordedEvents(state.triggers))

		if len(seen) < 2 {
			continue
		}

		namespaces := sortedKeys(seen)

		c.report.Hint("N34", state.file.Path, c.locateLine(state),
			"Pick one namespace for everything a service owns",
			"%s owns messages of %d namespaces: %s and %s", id, len(seen), namespaces[0], namespaces[1])
	}
}

func rememberNamespace(seen map[string]string, id string) {
	if namespace, _, ok := vocabulary.Split(id); ok {
		seen[namespace] = id
	}
}

func seenIn(seen map[string]string, ids []string) {
	for _, id := range ids {
		rememberNamespace(seen, id)
	}
}

func recordedEvents(triggers []model.Trigger) []string {
	var events []string

	for _, trigger := range triggers {
		events = append(events, trigger.Recorded...)
	}

	return events
}

func (c *compiler) checkFactPairing() {
	for _, id := range c.order {
		for command := range c.commandsOf(id) {
			c.checkFact(c.services[id], command)
		}
	}
}

func (c *compiler) commandsOf(service string) map[string]bool {
	commands := map[string]bool{}

	for _, decision := range c.services[service].decisions {
		commands[decision.Command] = true
	}

	return commands
}

func (c *compiler) checkFact(state *serviceState, command string) {
	verb := commandVerb(command)
	past, known := c.input.Lexicon.Past(verb)
	if !known {
		return
	}

	for _, decision := range state.decisions {
		for _, event := range decision.Events {
			if _, name, ok := vocabulary.Split(event); ok && slices.Contains(strings.Split(name, "_"), past) {
				return
			}
		}
	}

	c.report.Hint("N35", state.file.Path, c.locateLine(state),
		"Every action leaves a fact with its name on it: record an event whose name contains "+past,
		"command %s leaves no fact of its own: none of its events contains %q", command, past)
}

func commandVerb(command string) string {
	_, name, ok := vocabulary.Split(command)
	if !ok {
		return command
	}

	return strings.SplitN(name, "_", 2)[0]
}

func (c *compiler) checkCrossKindIds() {
	seen := map[string]model.NodeKind{}

	for _, ref := range c.sortedMessageRefs() {
		kind, taken := seen[ref.ID]

		if !taken {
			seen[ref.ID] = ref.Kind

			continue
		}

		state := c.services[c.messages[ref].Owner]

		c.report.Errorf("N33", state.file.Path, c.locateLine(state),
			"id %s is used as a %s and as a %s", ref.ID, kind, ref.Kind)
	}
}

func (c *compiler) messagePlaces() map[model.Ref]messagePlace {
	places := map[model.Ref]messagePlace{}

	remember := func(kind model.NodeKind, id, file string, line int) {
		ref := messageRef(kind, id)

		if _, taken := places[ref]; !taken && line > 0 {
			places[ref] = messagePlace{file: file, line: line}
		}
	}

	for _, id := range c.order {
		state := c.services[id]

		for _, decision := range state.decisions {
			line := state.file.ScenarioLine(id, decision.Scenario)
			remember(model.KindCommand, decision.Command, state.file.Path, line)

			for _, event := range decision.Events {
				remember(model.KindEvent, event, state.file.Path, line)
			}
		}

		for _, trigger := range state.triggers {
			for _, event := range trigger.Recorded {
				remember(model.KindEvent, event, state.file.Path, state.file.ScenarioLine(id, trigger.Scenario))
			}
		}

		for _, provided := range state.provided {
			for _, query := range provided.Messages {
				remember(model.KindQuery, query, state.file.Path, provided.Line)
			}
		}
	}

	return places
}
