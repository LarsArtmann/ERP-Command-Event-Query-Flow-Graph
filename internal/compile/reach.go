package compile

import (
	"slices"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

type walk struct {
	color map[model.Ref]int
	stack []model.Ref
	found map[string]bool
}

const (
	white = iota
	grey
	black
)

func (c *compiler) checkReachability() {
	for ref, message := range c.messages {
		state := c.services[message.Owner]

		if state == nil {
			continue
		}

		switch ref.Kind {
		case model.KindCommand:
			if len(c.edgesWhere(func(edge model.Edge) bool { return edge.To == ref })) == 0 {
				c.fail("S56", message.Owner, "",
					"command %s is unreachable: no gateway, external system or trigger dispatches it", ref.ID)
			}
		case model.KindEvent:
			if len(c.edgesFrom(ref)) == 0 {
				c.fail("S57", message.Owner, "",
					"event %s is an orphan: no trigger, projection or external system consumes it", ref.ID)
			}
		case model.KindQuery:
			fed := c.edgesWhere(func(edge model.Edge) bool { return edge.To == ref && edge.Kind == model.EdgeProjects })
			if len(fed) == 0 {
				c.fail("S58", message.Owner, "",
					"query %s answers nothing: the projection listens to no event that feeds it", ref.ID)
			}
		}
	}

	c.checkCycles()
}

func (c *compiler) checkCycles() {
	w := &walk{color: map[model.Ref]int{}, found: map[string]bool{}}

	for _, ref := range c.sortedMessageRefs() {
		if w.color[ref] == white {
			w.dfs(c, ref)
		}
	}
}

func (w *walk) dfs(c *compiler, ref model.Ref) {
	w.color[ref] = grey
	w.stack = append(w.stack, ref)

	for _, next := range c.nextMessages(ref) {
		switch w.color[next] {
		case white:
			w.dfs(c, next)
		case grey:
			w.report(c, next)
		case black:
		}
	}

	w.stack = w.stack[:len(w.stack)-1]
	w.color[ref] = black
}

func (w *walk) report(c *compiler, target model.Ref) {
	start := slices.Index(w.stack, target)
	if start < 0 {
		return
	}

	cycle := slices.Clone(w.stack[start:])
	key := cycleKey(cycle)

	if w.found[key] {
		return
	}

	w.found[key] = true

	c.report.Warnf("S61", "", 0, "%s", describeCycle(cycle))
}

func cycleKey(cycle []model.Ref) string {
	best := ""

	for i := range cycle {
		rotated := describeCycle(append(slices.Clone(cycle[i:]), cycle[:i]...))

		if best == "" || rotated < best {
			best = rotated
		}
	}

	return best
}

func (c *compiler) nextMessages(ref model.Ref) []model.Ref {
	var next []model.Ref

	for _, edge := range c.edgesFrom(ref) {
		if edge.Kind == model.EdgeProduces || edge.Kind == model.EdgeTriggers {
			next = append(next, edge.To)
		}
	}

	slices.SortFunc(next, compareRefs)

	return next
}

func compareRefs(a, b model.Ref) int {
	if a.Kind != b.Kind {
		if a.Kind < b.Kind {
			return -1
		}

		return 1
	}

	return compareStrings(a.ID, b.ID)
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func (c *compiler) sortedMessageRefs() []model.Ref {
	refs := make([]model.Ref, 0, len(c.messages))

	for ref := range c.messages {
		refs = append(refs, ref)
	}

	slices.SortFunc(refs, compareRefs)

	return refs
}
