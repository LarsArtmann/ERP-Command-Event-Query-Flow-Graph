package compile

import (
	"slices"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

func (c *compiler) finish() {
	for _, id := range c.order {
		state := c.services[id]

		if state.info.Kind == model.FlowKind {
			c.model.Flows = append(c.model.Flows, *state.flow)

			continue
		}

		c.model.Services = append(c.model.Services, state.info)
		c.model.Decisions = append(c.model.Decisions, state.decisions...)
		c.model.Triggers = append(c.model.Triggers, state.triggers...)

		if state.lifecycle != nil {
			c.model.Lifecycles = append(c.model.Lifecycles, *state.lifecycle)
		}
	}

	c.model.Actors = c.collectActors()
	c.model.Messages = c.messageList()
	c.model.Edges = c.sortedEdges()

	c.report.Sort()
}

func (c *compiler) collectActors() []model.Actor {
	actors := map[string][]string{}

	for _, service := range c.model.Services {
		for _, actor := range service.Actors {
			actors[actor] = append(actors[actor], service.ID)
		}
	}

	ids := sortedKeys(actors)
	result := make([]model.Actor, 0, len(ids))

	for _, id := range ids {
		result = append(result, model.Actor{ID: id, Services: sortedUnique(actors[id])})
	}

	return result
}

func (c *compiler) messageList() []model.Message {
	refs := c.sortedMessageRefs()
	result := make([]model.Message, 0, len(refs))

	for _, ref := range refs {
		message := *c.messages[ref]
		message.Users = c.usersOf(ref)

		result = append(result, message)
	}

	return result
}

func (c *compiler) usersOf(ref model.Ref) []string {
	switch ref.Kind {
	case model.KindCommand:
		return viaServices(c.edgesWhere(func(edge model.Edge) bool {
			return edge.To == ref && (edge.Kind == model.EdgeSubmits || edge.Kind == model.EdgeTriggers)
		}))
	case model.KindEvent:
		return viaServices(c.edgesFrom(ref))
	default:
		askers := c.edgesWhere(func(edge model.Edge) bool { return edge.To == ref && edge.Kind == model.EdgeObserves })

		return sortedUnique(mapIDs(askers, func(edge model.Edge) string { return edge.From.ID }))
	}
}

func mapIDs(edges []model.Edge, pick func(model.Edge) string) []string {
	ids := make([]string, 0, len(edges))

	for _, edge := range edges {
		ids = append(ids, pick(edge))
	}

	return ids
}

func (c *compiler) sortedEdges() []model.Edge {
	edges := slices.Clone(c.edges)

	slices.SortFunc(edges, func(a, b model.Edge) int {
		if order := compareStrings(string(a.Kind), string(b.Kind)); order != 0 {
			return order
		}

		if order := compareRefs(a.From, b.From); order != 0 {
			return order
		}

		if order := compareRefs(a.To, b.To); order != 0 {
			return order
		}

		return compareStrings(a.Via, b.Via)
	})

	return edges
}
