package compile

import (
	"slices"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

const (
	flowForms = `flow steps are: the command "x" is dispatched, the event "x" is recorded, and as last step the query "x" is asked or the command "x" is rejected with "Reason"`
)

func (c *compiler) collectFlows() {
	for _, id := range c.order {
		state := c.services[id]

		if state.info.Kind != model.FlowKind || state.flow == nil {
			continue
		}

		if len(state.feature.Scenarios) == 0 {
			c.fail("G26", id, "", "flow %s has no variant", id)
		}

		seen := map[string]bool{}

		for _, scenario := range state.feature.Scenarios {
			if seen[scenario.Name] {
				c.fail("G26", id, scenario.Name, "variant %q appears twice", scenario.Name)

				continue
			}

			seen[scenario.Name] = true

			if variant, ok := c.variant(state, scenario); ok {
				state.flow.Variants = append(state.flow.Variants, variant)
			}
		}
	}
}

func (c *compiler) variant(state *serviceState, scenario gflsrc.Scenario) (model.Variant, bool) {
	kind, count := variantKind(scenario)

	if count != 1 {
		c.fail("G26", state.info.ID, scenario.Name,
			"a variant carries exactly one of @happy-path, @exception, @compensation, @alternative; found %d", count)

		return model.Variant{}, false
	}

	if len(scenario.Steps) < 2 {
		c.fail("G26", state.info.ID, scenario.Name, "a variant has at least two steps, the last one a fact or a read")

		return model.Variant{}, false
	}

	variant := model.Variant{Name: scenario.Name, Kind: kind}

	for index, raw := range scenario.Steps {
		hop, ok := c.hop(state, scenario, index, raw)
		if !ok {
			return model.Variant{}, false
		}

		variant.Steps = append(variant.Steps, hop)
	}

	c.linkVariant(state, &variant)

	return variant, true
}

func variantKind(scenario gflsrc.Scenario) (model.VariantKind, int) {
	var kind model.VariantKind

	count := 0

	for tag, candidate := range variantTags {
		if scenario.HasTag(tag) {
			kind = candidate
			count++
		}
	}

	return kind, count
}

func (c *compiler) hop(state *serviceState, scenario gflsrc.Scenario, index int, raw gflsrc.Step) (model.Step, bool) {
	parsed := ParseStep(raw.Text)
	last := index == len(scenario.Steps)-1
	first := index == 0

	if first && (raw.Keyword != keywordWhen || parsed.Form != FormCommandsDispatched) {
		c.failStep("G26", state.info.ID, scenario.Name, raw, `a variant starts with: When the command "x" is dispatched`)

		return model.Step{}, false
	}

	if !first && !slices.Contains(outcomeKeywords, raw.Keyword) {
		c.failStep("G27", state.info.ID, scenario.Name, raw, "steps after the first start with Then, And or But, not %s", raw.Keyword)

		return model.Step{}, false
	}

	hop, valid := flowHop(parsed, last)
	if !valid {
		c.failStep("G27", state.info.ID, scenario.Name, raw, flowForms)

		return model.Step{}, false
	}

	if !c.messageExists(hopStepKind(hop.Kind), hop.Message) {
		c.failStep("S50", state.info.ID, scenario.Name, raw, "%s %s does not exist", hopStepKind(hop.Kind), hop.Message)

		return model.Step{}, false
	}

	return hop, true
}

func hopStepKind(kind model.StepKind) model.NodeKind {
	switch kind {
	case model.EventRecorded:
		return model.KindEvent
	case model.QueryAsked:
		return model.KindQuery
	default:
		return model.KindCommand
	}
}

func flowHop(parsed Step, last bool) (model.Step, bool) {
	single := len(parsed.Messages) == 1

	switch {
	case parsed.Form == FormCommandsDispatched && single:
		return model.Step{Kind: model.CommandDispatched, Message: parsed.Messages[0]}, true
	case parsed.Form == FormEventsRecorded && single:
		return model.Step{Kind: model.EventRecorded, Message: parsed.Messages[0]}, true
	case parsed.Form == FormQueryAsked && last:
		return model.Step{Kind: model.QueryAsked, Message: parsed.Messages[0]}, true
	case parsed.Form == FormCommandRejected && last:
		return model.Step{Kind: model.CommandRejected, Message: parsed.Messages[0], Rejection: parsed.Reason}, true
	default:
		return model.Step{}, false
	}
}

func (c *compiler) linkVariant(state *serviceState, variant *model.Variant) {
	steps := variant.Steps

	first := messageRef(model.KindCommand, steps[0].Message)
	steps[0].By = c.viaTo(first, model.EdgeSubmits, model.EdgeTriggers)

	if len(steps[0].By) == 0 {
		c.fail("S60", state.info.ID, variant.Name,
			"the flow starts with command %s, but nothing dispatches it: no gateway, external system or trigger", steps[0].Message)
	}

	for index := 1; index < len(steps); index++ {
		c.linkHop(state, variant, index)
	}
}

func (c *compiler) linkHop(state *serviceState, variant *model.Variant, index int) {
	previous, current := variant.Steps[index-1], variant.Steps[index]
	steps := variant.Steps

	from := messageRef(hopStepKind(previous.Kind), previous.Message)

	switch {
	case previous.Kind == model.QueryAsked:
		c.fail("S60", state.info.ID, variant.Name, "a query ends a variant: nothing follows the query %s", previous.Message)
	case previous.Kind == model.CommandRejected:
		c.fail("S60", state.info.ID, variant.Name, "a rejection ends a variant: nothing follows the rejected command %s", previous.Message)
	case current.Kind == model.CommandDispatched && previous.Kind == model.EventRecorded:
		steps[index].By = c.reaction(from, messageRef(model.KindCommand, current.Message))
		c.requireBy(steps[index].By, state, variant, index,
			"no saga or policy reacts to event %s by dispatching command %s", previous.Message, current.Message)
	case current.Kind == model.EventRecorded && previous.Kind == model.EventRecorded:
		steps[index].By = c.viaFor(from, model.EdgeProduces, "")
		c.requireBy(steps[index].By, state, variant, index, "no saga or policy records event %s after observing event %s", current.Message, previous.Message)
	case current.Kind == model.EventRecorded && previous.Kind == model.CommandDispatched:
		steps[index].By = c.viaFor(from, model.EdgeProduces, "")
		c.requireBy(steps[index].By, state, variant, index, "the decision of command %s does not record event %s", previous.Message, current.Message)
	case current.Kind == model.QueryAsked:
		steps[index].By = c.viaFor(from, model.EdgeProjects, "")
		c.requireBy(steps[index].By, state, variant, index, "no projection feeds the query %s from event %s", current.Message, previous.Message)
	case current.Kind == model.CommandDispatched:
		steps[index].By = c.handover(from, messageRef(model.KindCommand, current.Message))
		c.requireBy(steps[index].By, state, variant, index,
			"handover: no gateway asks the query %s and also dispatches the command %s", previous.Message, current.Message)
	case current.Kind == model.CommandRejected:
		c.checkRejection(previous, current, state, variant, index)
	}
}

func (c *compiler) checkRejection(previous, current model.Step, state *serviceState, variant *model.Variant, index int) {
	command := messageRef(model.KindCommand, current.Message)

	if previous.Kind != model.CommandDispatched || previous.Message != current.Message {
		c.fail("S60", state.info.ID, variant.Name, "a rejection follows the command it rejects: %s", current.Message)

		return
	}

	aggregate := c.services[c.messages[command].Owner]

	found := slices.ContainsFunc(aggregate.decisions, func(decision model.Decision) bool {
		return decision.Command == current.Message && decision.Rejection == current.Rejection
	})

	if !found {
		c.fail("S60", state.info.ID, variant.Name, "the decision of command %s never rejects with %s", current.Message, current.Rejection)

		return
	}

	variant.Steps[index].By = []string{aggregate.info.ID}
}

func (c *compiler) viaFor(from model.Ref, kinds ...model.EdgeKind) []string {
	return viaServices(c.edgesWhere(func(edge model.Edge) bool {
		return edge.From == from && slices.Contains(kinds, edge.Kind)
	}))
}

func (c *compiler) reaction(from, to model.Ref) []string {
	var reactors []string

	for _, trigger := range c.edgesWhere(func(edge model.Edge) bool {
		return edge.To == from && edge.Kind == model.EdgeProduces && edge.From.Kind == model.KindEvent
	}) {
		for _, edge := range c.edgesWhere(func(edge model.Edge) bool {
			return edge.From == trigger.From && edge.To == to && edge.Kind == model.EdgeTriggers && edge.Via == trigger.Via
		}) {
			reactors = append(reactors, edge.Via)
		}
	}

	return sortedUnique(append(reactors, c.viaFor(from, model.EdgeTriggers)...))
}

func (c *compiler) viaTo(to model.Ref, kinds ...model.EdgeKind) []string {
	return viaServices(c.edgesWhere(func(edge model.Edge) bool {
		return edge.To == to && slices.Contains(kinds, edge.Kind)
	}))
}

func (c *compiler) handover(from, to model.Ref) []string {
	askers := mapIDs(c.edgesWhere(func(edge model.Edge) bool { return edge.To == from }), func(edge model.Edge) string {
		return edge.From.ID
	})
	submitters := viaServices(c.edgesWhere(func(edge model.Edge) bool { return edge.To == to && edge.Kind == model.EdgeSubmits }))

	var both []string

	for _, asker := range askers {
		if slices.Contains(submitters, asker) {
			both = append(both, asker)
		}
	}

	return both
}

func (c *compiler) requireBy(by []string, state *serviceState, variant *model.Variant, index int, format string, args ...any) {
	if len(by) == 0 {
		c.fail("S60", state.info.ID, variant.Name, format, args...)
	}
}
