package compile

import (
	"slices"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

func (c *compiler) linkEdges() {
	for _, id := range c.order {
		state := c.services[id]

		for _, decision := range state.decisions {
			for _, event := range decision.Events {
				c.addEdge(model.Edge{
					Kind: model.EdgeProduces,
					From: messageRef(model.KindCommand, decision.Command),
					To:   messageRef(model.KindEvent, event),
					Via:  id,
					Why:  decision.Scenario,
				})
			}
		}

		for _, trigger := range state.triggers {
			c.linkTrigger(state, trigger)
		}

		for _, listens := range state.listens {
			c.linkListens(state, listens)
		}

		for _, provided := range state.provided {
			c.linkProvided(state, provided)
		}

		for _, forwards := range state.forwards {
			c.linkForwards(state, forwards)
		}
	}

	c.checkGateways()
	c.checkLifecycles()
}

func actor(service string) model.Ref {
	return model.Ref{Kind: model.KindActor, ID: service}
}

func (c *compiler) linkTrigger(state *serviceState, trigger model.Trigger) {
	observed := messageRef(model.KindEvent, trigger.Observed)
	c.requireIn(model.KindEvent, trigger.Observed, state, trigger.Scenario)

	for _, event := range trigger.Recorded {
		c.addEdge(model.Edge{Kind: model.EdgeProduces, From: observed, To: messageRef(model.KindEvent, event), Via: state.info.ID, Why: trigger.Scenario})
	}

	for _, command := range trigger.Dispatched {
		c.requireIn(model.KindCommand, command, state, trigger.Scenario)
		c.addEdge(model.Edge{Kind: model.EdgeTriggers, From: observed, To: messageRef(model.KindCommand, command), Via: state.info.ID, Why: trigger.Scenario})
	}

	for _, query := range trigger.Consulted {
		c.requireIn(model.KindQuery, query, state, trigger.Scenario)
		c.addEdge(model.Edge{Kind: model.EdgeObserves, From: actor(state.info.ID), To: messageRef(model.KindQuery, query), Via: state.info.ID, Why: trigger.Scenario})
	}
}

func (c *compiler) linkListens(state *serviceState, listens declaredMessages) {
	for _, id := range listens.Messages {
		if !c.requireAt(model.KindEvent, id, state, listens.Line) {
			continue
		}

		ref := messageRef(model.KindEvent, id)
		producer := c.messages[ref].Owner

		if producer != listens.Target {
			c.report.Hint("S51", state.file.Path, listens.Line,
				"ListensFrom names the producer",
				"%s listens to event %s from %s, but %s produces it", state.info.ID, id, listens.Target, producer)
		}

		if state.info.Kind == model.External {
			c.addEdge(model.Edge{Kind: model.EdgeObserves, From: actor(state.info.ID), To: ref, Via: state.info.ID})

			continue
		}

		for _, query := range c.queriesOf(state.info.ID) {
			c.addEdge(model.Edge{Kind: model.EdgeProjects, From: ref, To: messageRef(model.KindQuery, query), Via: state.info.ID})
		}
	}
}

func (c *compiler) linkProvided(state *serviceState, provided declaredMessages) {
	target := c.services[provided.Target]
	if target == nil {
		return
	}

	if !slices.Contains(askerKinds, target.info.Kind) {
		c.report.Hint("S51", state.file.Path, provided.Line,
			"ProvidesTo names who asks: a gateway, an external system, a saga or a policy",
			"%s provides queries to %s, a %s, which cannot ask", state.info.ID, provided.Target, target.info.Kind)
	}

	for _, query := range provided.Messages {
		c.addEdge(model.Edge{
			Kind: model.EdgeObserves,
			From: actor(provided.Target),
			To:   messageRef(model.KindQuery, query),
			Via:  state.info.ID,
		})
	}
}

func (c *compiler) linkForwards(state *serviceState, forwards declaredMessages) {
	for _, id := range forwards.Messages {
		if !c.requireAt(model.KindCommand, id, state, forwards.Line) {
			continue
		}

		handler := c.messages[messageRef(model.KindCommand, id)].Owner

		if handler != forwards.Target {
			c.report.Hint("S51", state.file.Path, forwards.Line,
				"EmitsTo names the handler",
				"%s sends command %s to %s, but %s handles it", state.info.ID, id, forwards.Target, handler)
		}

		c.addEdge(model.Edge{Kind: model.EdgeSubmits, From: actor(state.info.ID), To: messageRef(model.KindCommand, id), Via: state.info.ID})
	}
}

func (c *compiler) requireIn(kind model.NodeKind, id string, state *serviceState, scenario string) bool {
	return c.requireAt(kind, id, state, state.file.ScenarioLine(state.info.ID, scenario))
}

func (c *compiler) requireAt(kind model.NodeKind, id string, state *serviceState, line int) bool {
	if c.messageExists(kind, id) {
		return true
	}

	c.report.Hint("S50", state.file.Path, line,
		"Declare it first: a decision declares its command and events, a trigger its recorded events, ProvidesTo its queries",
		"%s %s does not exist", kind, id)

	return false
}

func (c *compiler) checkGateways() {
	for _, id := range c.order {
		state := c.services[id]

		if state.info.Kind == model.Gateway && len(state.forwards) == 0 && len(c.edgesTo(actor(id))) == 0 {
			c.report.Hint("S55", state.file.Path, c.locateLine(state),
				"A gateway forwards at least one command with EmitsTo, or a projection serves it queries with ProvidesTo",
				"gateway %s neither forwards a command nor is served a query", id)
		}
	}
}

func (c *compiler) checkLifecycles() {
	for _, id := range c.order {
		state := c.services[id]

		if state.lifecycle != nil {
			c.checkLifecycleCoverage(state, state.lifecycle)
		}
	}
}

func (c *compiler) locateLine(state *serviceState) int {
	return state.file.FeatureLine(state.info.ID)
}
