package compile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

const (
	tagDecision     = "decision"
	tagTrigger      = "trigger"
	tagLifecycle    = "lifecycle"
	tagHappyPath    = "happy-path"
	tagCompensation = "compensation"
	tagException    = "exception"
	tagAlternative  = "alternative"
	keywordWhen     = "When"
	keywordGiven    = "Given"
)

var variantTags = map[string]model.VariantKind{
	tagHappyPath:    model.HappyPath,
	tagCompensation: model.Compensation,
	tagException:    model.Exception,
	tagAlternative:  model.Alternative,
}

var outcomeKeywords = []string{"Then", "And", "But"}

func (c *compiler) collectScenarios() {
	for _, id := range c.order {
		state := c.services[id]

		switch state.info.Kind {
		case model.Aggregate:
			c.aggregateScenarios(state)
		case model.Saga, model.Policy:
			c.reactorScenarios(state)
		case model.Projection, model.Gateway, model.External:
			c.noScenarios(state)
		case model.FlowKind:
		}
	}
}

func (c *compiler) aggregateScenarios(state *serviceState) {
	var lifecycle *gflsrc.Scenario

	for _, scenario := range state.feature.Scenarios {
		switch {
		case scenario.HasTag(tagDecision):
			if decision, ok := c.decision(state, scenario); ok {
				state.decisions = append(state.decisions, decision)
			}
		case scenario.HasTag(tagLifecycle):
			if lifecycle != nil {
				c.fail("G25", state.info.ID, scenario.Name, "%s has more than one @lifecycle scenario", state.info.ID)

				continue
			}

			lifecycle = &scenario
		case scenario.HasTag(tagTrigger):
			c.fail("G20", state.info.ID, scenario.Name,
				"an aggregate decides, it does not react: move this scenario to a saga or a policy")
		default:
			c.fail("G20", state.info.ID, scenario.Name,
				"scenario has no profile tag: tag it @decision or @lifecycle")
		}
	}

	if len(state.decisions) == 0 {
		c.fail("G20", state.info.ID, "", "aggregate %s has no @decision scenario", state.info.ID)
	}

	if lifecycle == nil {
		c.fail("G20", state.info.ID, "", "aggregate %s has no @lifecycle scenario", state.info.ID)

		return
	}

	state.lifecycle = c.lifecycle(state, *lifecycle)
}

func (c *compiler) decision(state *serviceState, scenario gflsrc.Scenario) (model.Decision, bool) {
	name := state.info.ID

	if len(scenario.Steps) != 2 {
		c.fail("G23", name, scenario.Name,
			"a decision has exactly two steps: When the command is dispatched, Then the outcome; found %d", len(scenario.Steps))

		return model.Decision{}, false
	}

	when, then := scenario.Steps[0], scenario.Steps[1]
	command := ParseStep(when.Text)

	if when.Keyword != keywordWhen || command.Form != FormCommandsDispatched || len(command.Messages) != 1 {
		c.failStep("G23", name, scenario.Name, when,
			`a decision starts with: When the command "x" is dispatched`)

		return model.Decision{}, false
	}

	outcome := ParseStep(then.Text)

	decision := model.Decision{Command: command.Messages[0], Happy: scenario.HasTag(tagHappyPath), Scenario: scenario.Name}

	switch outcome.Form {
	case FormEventsRecorded:
		if !c.checkKeywords(name, scenario.Name, then) {
			return model.Decision{}, false
		}

		decision.Events = outcome.Messages
	case FormCommandRejected:
		if !c.checkKeywords(name, scenario.Name, then) {
			return model.Decision{}, false
		}

		if outcome.Messages[0] != decision.Command {
			c.failStep("G23", name, scenario.Name, then, "the rejected command must be %s", decision.Command)

			return model.Decision{}, false
		}

		if !pascalPattern.MatchString(outcome.Reason) {
			c.failStep("N36", name, scenario.Name, then, "rejection reason %s is not a PascalCase code", outcome.Reason)
		}

		decision.Rejection = outcome.Reason
	default:
		c.failStep("G23", name, scenario.Name, then,
			`a decision ends with: Then the events "a, b" are recorded, or Then the command "x" is rejected with "Reason" (an action leaves a fact: every fact is an event)`)

		return model.Decision{}, false
	}

	return decision, true
}

func (c *compiler) checkKeywords(feature, scenario string, steps ...gflsrc.Step) bool {
	ok := true

	for _, step := range steps {
		if !slices.Contains(outcomeKeywords, step.Keyword) {
			c.failStep("G23", feature, scenario, step, "outcome steps start with Then, And or But, not %s", step.Keyword)
			ok = false
		}
	}

	return ok
}

func (c *compiler) reactorScenarios(state *serviceState) {
	for _, scenario := range state.feature.Scenarios {
		if !scenario.HasTag(tagTrigger) {
			c.fail("G21", state.info.ID, scenario.Name, "a %s reacts: tag the scenario @trigger", state.info.Kind)

			continue
		}

		if trigger, ok := c.trigger(state, scenario); ok {
			state.triggers = append(state.triggers, trigger)
		}
	}

	if len(state.triggers) == 0 {
		c.fail("G21", state.info.ID, "", "%s %s has no @trigger scenario", state.info.Kind, state.info.ID)
	}
}

func (c *compiler) trigger(state *serviceState, scenario gflsrc.Scenario) (model.Trigger, bool) {
	name := state.info.ID

	if len(scenario.Steps) < 2 {
		c.fail("G24", name, scenario.Name, "a trigger has a When step and at least one Then step; found %d", len(scenario.Steps))

		return model.Trigger{}, false
	}

	when := scenario.Steps[0]
	observed := ParseStep(when.Text)

	if when.Keyword != keywordWhen || observed.Form != FormEventObserved {
		c.failStep("G24", name, scenario.Name, when, `a trigger starts with: When the event "x" is observed`)

		return model.Trigger{}, false
	}

	trigger := model.Trigger{Observed: observed.Messages[0], Kind: triggerKind(scenario), Scenario: scenario.Name}
	acting := false

	for _, step := range scenario.Steps[1:] {
		outcome := ParseStep(step.Text)
		valid := c.checkKeywords(name, scenario.Name, step)

		switch outcome.Form {
		case FormEventsRecorded:
			trigger.Recorded = append(trigger.Recorded, outcome.Messages...)
			acting = true
		case FormCommandsDispatched:
			trigger.Dispatched = append(trigger.Dispatched, outcome.Messages...)
			acting = true
		case FormQueryConsulted:
			trigger.Consulted = append(trigger.Consulted, outcome.Messages...)
		case FormCommandRejected:
			c.failStep("G24", name, scenario.Name, step, "a trigger cannot reject a command, only an aggregate decides")
			valid = false
		default:
			c.failStep("G27", name, scenario.Name, step,
				`a trigger reacts with: Then the event "p" is recorded, Then the commands "a, b" are dispatched, or Then the query "q" is consulted`)
			valid = false
		}

		if !valid {
			return model.Trigger{}, false
		}
	}

	if !acting {
		c.fail("G24", name, scenario.Name, "a trigger acts: record an event or dispatch a command, consulting a query alone changes nothing")

		return model.Trigger{}, false
	}

	return trigger, true
}

func triggerKind(scenario gflsrc.Scenario) model.VariantKind {
	for tag, kind := range variantTags {
		if scenario.HasTag(tag) {
			return kind
		}
	}

	return model.HappyPath
}

func (c *compiler) noScenarios(state *serviceState) {
	for _, scenario := range state.feature.Scenarios {
		c.fail("G22", state.info.ID, scenario.Name,
			"a %s has no scenarios: its relationships and the scenarios of other services say everything", state.info.Kind)
	}
}

func (c *compiler) lifecycle(state *serviceState, scenario gflsrc.Scenario) *model.Lifecycle {
	name := state.info.ID

	if len(scenario.Steps) != 1 {
		c.fail("G25", name, scenario.Name, "a lifecycle is one step with a table; found %d steps", len(scenario.Steps))

		return nil
	}

	table := scenario.Steps[0].Table
	if !validLifecycleHeader(table) {
		c.fail("G25", name, scenario.Name, "the lifecycle table starts with the columns from, command, event, to")

		return nil
	}

	result := &model.Lifecycle{Service: name}
	states := map[string]bool{}
	branches := map[string]bool{}
	rows := map[string]bool{}

	for _, decision := range state.decisions {
		for _, event := range decision.Events {
			branches[decision.Command+" -> "+event] = true
		}
	}

	for _, row := range table[1:] {
		if len(row) != 4 {
			c.fail("G25", name, scenario.Name, "lifecycle row %s needs the four cells from, command, event, to", strings.Join(row, " | "))

			continue
		}

		transition := model.Transition{From: row[0], Command: row[1], Event: row[2], To: row[3]}

		if !c.validTransition(transition, branches, rows, name, scenario.Name) {
			continue
		}

		if transition.From == newState {
			if result.Initial != "" {
				c.fail("G25", name, scenario.Name, "only one transition may start from %s", newState)
			}

			result.Initial = transition.To
		}

		states[transition.From] = true
		states[transition.To] = true
		result.Transitions = append(result.Transitions, transition)
	}

	result.States = sortedKeysFiltered(states)

	return result
}

func validLifecycleHeader(table [][]string) bool {
	if len(table) < 2 || len(table[0]) != 4 {
		return false
	}

	for i, column := range []string{"from", "command", "event", "to"} {
		if !strings.EqualFold(table[0][i], column) {
			return false
		}
	}

	return true
}

func (c *compiler) validTransition(transition model.Transition, branches, rows map[string]bool, feature, scenario string) bool {
	key := transition.Command + " -> " + transition.Event

	if !branches[key] {
		c.fail("G25", feature, scenario, "lifecycle row %s is not a decision of %s", key, feature)

		return false
	}

	rowKey := fmt.Sprintf("%s|%s|%s|%s", transition.From, transition.Command, transition.Event, transition.To)
	if rows[rowKey] {
		c.fail("G25", feature, scenario, "lifecycle row %s appears twice", key)

		return false
	}

	rows[rowKey] = true

	if transition.From != newState && !pascalPattern.MatchString(strings.ReplaceAll(transition.From, " ", "")) {
		c.fail("G25", feature, scenario, "state %s is not a PascalCase name", transition.From)
	}

	if !pascalPattern.MatchString(strings.ReplaceAll(transition.To, " ", "")) {
		c.fail("G25", feature, scenario, "state %s is not a PascalCase name", transition.To)
	}

	return true
}

func sortedKeysFiltered(states map[string]bool) []string {
	result := make([]string, 0, len(states))

	for state := range states {
		if state != newState {
			result = append(result, state)
		}
	}

	slices.Sort(result)

	return result
}

func (c *compiler) checkLifecycleCoverage(state *serviceState, lifecycle *model.Lifecycle) {
	for _, decision := range state.decisions {
		for _, event := range decision.Events {
			if !slices.ContainsFunc(lifecycle.Transitions, func(t model.Transition) bool {
				return t.Command == decision.Command && t.Event == event
			}) {
				c.fail("G25", state.info.ID, decision.Scenario,
					"the lifecycle table has no row for %s -> %s", decision.Command, event)
			}
		}
	}
}
