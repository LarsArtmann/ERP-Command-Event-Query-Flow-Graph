package compile

import (
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

const (
	relListensFrom = "ListensFrom"
	relEmitsTo     = "EmitsTo"
	relProvidesTo  = "ProvidesTo"
)

type relationshipShape struct {
	key  string
	fits []model.ServiceKind
	verb string
}

var relationshipShapes = map[string]relationshipShape{
	relListensFrom: {key: "events", fits: []model.ServiceKind{model.Projection, model.External}, verb: "listens to events from"},
	relEmitsTo:     {key: "commands", fits: []model.ServiceKind{model.Gateway, model.External}, verb: "sends commands to"},
	relProvidesTo:  {key: "queries", fits: []model.ServiceKind{model.Projection}, verb: "serves queries to"},
}

var askerKinds = []model.ServiceKind{model.Gateway, model.External, model.Saga, model.Policy}

func (c *compiler) collectRelationships() {
	for _, id := range c.order {
		state := c.services[id]
		seen := map[string]int{}

		for _, relationship := range state.feature.Relationships {
			occurrence := seen[relationship.Type]
			seen[relationship.Type] = occurrence + 1

			c.checkRelationship(state, relationship, occurrence)
		}
	}
}

func (c *compiler) checkRelationship(state *serviceState, relationship gflsrc.Relationship, occurrence int) {
	line := relationshipLine(state, relationship.Type, occurrence)

	shape, known := relationshipShapes[relationship.Type]
	if !known {
		c.report.Hint("S55", state.file.Path, line,
			"Use ListensFrom, EmitsTo or ProvidesTo",
			"%s: %s is not a relationship of the profile", state.info.ID, relationship.Type)

		return
	}

	if !slices.Contains(shape.fits, state.info.Kind) {
		c.report.Hint("S55", state.file.Path, line,
			"Only a "+joinKinds(shape.fits)+" carries "+relationship.Type+
				". A saga or a policy declares its edges in @trigger scenarios, an aggregate in @decision scenarios.",
			"%s is a %s and cannot declare %s", state.info.ID, state.info.Kind, relationship.Type)

		return
	}

	for _, target := range relationship.Targets {
		declared := c.declaredTarget(state, shape, target, line, relationship.Type)
		if declared == nil {
			continue
		}

		switch relationship.Type {
		case relListensFrom:
			state.listens = append(state.listens, *declared)
		case relProvidesTo:
			state.provided = append(state.provided, *declared)
		case relEmitsTo:
			state.forwards = append(state.forwards, *declared)
		}
	}
}

func relationshipLine(state *serviceState, relationshipType string, occurrence int) int {
	lines := state.file.RelationshipLines(state.info.ID, relationshipType)
	if occurrence < len(lines) {
		return lines[occurrence]
	}

	if len(lines) > 0 {
		return lines[len(lines)-1]
	}

	return state.file.FeatureLine(state.info.ID)
}

func (c *compiler) declaredTarget(state *serviceState, shape relationshipShape, target gflsrc.Target, line int, relationshipType string) *declaredMessages {
	if target.Constraint == nil || target.Constraint.Key != shape.key {
		c.report.Hint("S55", state.file.Path, line,
			"Write the constraint as with "+shape.key+"=\"a, b\"",
			"%s: %s needs the constraint with %s=\"...\"", state.info.ID, shape.verb, shape.key)

		return nil
	}

	messages := gflsrc.SplitList(target.Constraint.Value)
	if len(messages) == 0 {
		c.report.Errorf("S55", state.file.Path, line, "%s: %s %s names no %s", state.info.ID, shape.verb, target.Feature, shape.key)

		return nil
	}

	return &declaredMessages{Target: target.Feature, Messages: messages, Line: line}
}

func joinKinds(kinds []model.ServiceKind) string {
	var result strings.Builder

	for i, kind := range kinds {
		if i > 0 {
			result.WriteString(" or a ")
		}

		result.WriteString(string(kind))
	}

	return result.String()
}
