package compile

import (
	"slices"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

type ownershipRule struct {
	kind   model.NodeKind
	rule   string
	verb   string
	noun   string
	plural string
}

var ownershipRules = map[model.NodeKind]ownershipRule{
	model.KindCommand: {kind: model.KindCommand, rule: "S52", verb: "handles", noun: "command", plural: "aggregates"},
	model.KindEvent:   {kind: model.KindEvent, rule: "S53", verb: "records", noun: "event", plural: "services"},
	model.KindQuery:   {kind: model.KindQuery, rule: "S54", verb: "provides", noun: "query", plural: "projections"},
}

func (c *compiler) collectMessages() {
	for _, id := range c.order {
		state := c.services[id]

		switch state.info.Kind {
		case model.Aggregate:
			c.declareAggregateMessages(state)
		case model.Saga, model.Policy:
			c.declareReactorMessages(state)
		case model.Projection:
			for _, provided := range state.provided {
				for _, query := range provided.Messages {
					c.declare(model.KindQuery, query, state.info.ID, state, "", provided.Line)
				}
			}
		case model.Gateway, model.External, model.FlowKind:
		}
	}
}

func (c *compiler) declareAggregateMessages(state *serviceState) {
	for _, decision := range state.decisions {
		c.declare(model.KindCommand, decision.Command, state.info.ID, state, decision.Scenario, 0)

		for _, event := range decision.Events {
			c.declare(model.KindEvent, event, state.info.ID, state, decision.Scenario, 0)
		}
	}
}

func (c *compiler) declareReactorMessages(state *serviceState) {
	for _, trigger := range state.triggers {
		for _, event := range trigger.Recorded {
			c.declare(model.KindEvent, event, state.info.ID, state, trigger.Scenario, 0)
		}
	}
}

func (c *compiler) declare(kind model.NodeKind, id, owner string, state *serviceState, scenario string, line int) {
	ref := messageRef(kind, id)
	rule := ownershipRules[kind]

	if line == 0 {
		_, line = c.locate(state.info.ID, scenario)
	}

	existing, taken := c.messages[ref]
	if !taken {
		c.messages[ref] = &model.Message{Kind: kind, ID: id, Owner: owner}

		return
	}

	if existing.Owner == owner {
		return
	}

	c.report.Hint(rule.rule, state.file.Path, line,
		"Exactly one of the "+rule.plural+" owns a "+rule.noun+"; keep it at "+existing.Owner,
		"%s %s is already owned by %s, so %s cannot own it too", rule.noun, id, existing.Owner, owner)
}

func (c *compiler) messageExists(kind model.NodeKind, id string) bool {
	_, ok := c.messages[messageRef(kind, id)]

	return ok
}

func (c *compiler) queriesOf(service string) []string {
	state := c.services[service]

	if state == nil {
		return nil
	}

	var queries []string

	for _, provided := range state.provided {
		queries = append(queries, provided.Messages...)
	}

	return sortedUnique(queries)
}

func (c *compiler) addEdge(edge model.Edge) {
	if slices.ContainsFunc(c.edges, func(existing model.Edge) bool { return edgeKey(existing) == edgeKey(edge) }) {
		c.report.Errorf("S62", "", 0, "duplicate edge %s from %s %s to %s %s via %s",
			edge.Kind, edge.From.Kind, edge.From.ID, edge.To.Kind, edge.To.ID, edge.Via)

		return
	}

	c.edges = append(c.edges, edge)
}

func (c *compiler) edgesFrom(ref model.Ref) []model.Edge {
	return c.edgesWhere(func(edge model.Edge) bool { return edge.From == ref })
}

func (c *compiler) edgesTo(ref model.Ref) []model.Edge {
	return c.edgesWhere(func(edge model.Edge) bool { return edge.To == ref })
}

func (c *compiler) edgesWhere(keep func(model.Edge) bool) []model.Edge {
	var result []model.Edge

	for _, edge := range c.edges {
		if keep(edge) {
			result = append(result, edge)
		}
	}

	return result
}

func viaServices(edges []model.Edge) []string {
	services := make([]string, 0, len(edges))

	for _, edge := range edges {
		services = append(services, edge.Via)
	}

	return sortedUnique(services)
}
