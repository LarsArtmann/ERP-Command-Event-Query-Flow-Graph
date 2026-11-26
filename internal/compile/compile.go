package compile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/finding"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/manifest"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/vocabulary"
)

type Input struct {
	Manifest manifest.Manifest
	Sources  gflsrc.Sources
	Lexicon  vocabulary.Lexicon
}

type Result struct {
	Model  model.Model
	Report finding.Report
}

type serviceState struct {
	info      model.Service
	file      gflsrc.File
	feature   gflsrc.Feature
	decisions []model.Decision
	triggers  []model.Trigger
	lifecycle *model.Lifecycle
	provided  []declaredMessages
	listens   []declaredMessages
	forwards  []declaredMessages
	flow      *model.Flow
}

type declaredMessages struct {
	Target   string
	Messages []string
	Line     int
}

type storeClaim struct {
	role  storeRole
	owner string
}

type compiler struct {
	input    Input
	report   finding.Report
	model    model.Model
	services map[string]*serviceState
	order    []string
	messages map[model.Ref]*model.Message
	edges    []model.Edge
	stores   map[string]storeClaim
}

func Compile(input Input) Result {
	state := &compiler{
		input:    input,
		services: map[string]*serviceState{},
		messages: map[model.Ref]*model.Message{},
		stores:   map[string]storeClaim{},
	}

	state.collectServices()
	state.collectScenarios()
	state.collectRelationships()
	state.collectMessages()
	state.linkEdges()
	state.collectFlows()
	state.checkReachability()
	state.checkNames()
	state.finish()

	return Result{Model: state.model, Report: state.report}
}

func (c *compiler) recordStore(storeID string, role storeRole, owner, file string, line int) {
	claim, taken := c.stores[storeID]
	if !taken {
		c.stores[storeID] = storeClaim{role: role, owner: owner}

		return
	}

	if claim.role == role {
		return
	}

	c.report.Hint("P14", file, line,
		"Give the "+storeRoleNames[role]+" of "+owner+" its own id",
		"data store %s is the %s of %s and the %s of %s",
		storeID, storeRoleNames[claim.role], claim.owner, storeRoleNames[role], owner)
}

func (c *compiler) add(service *serviceState) {
	c.services[service.info.ID] = service
	c.order = append(c.order, service.info.ID)
}

func (c *compiler) fail(rule, feature, scenario string, format string, args ...any) {
	file, line := c.locate(feature, scenario)

	c.report.Errorf(rule, file, line, format, args...)
}

func (c *compiler) failStep(rule, feature, scenario string, step gflsrc.Step, format string, args ...any) {
	state := c.services[feature]
	if state == nil {
		c.fail(rule, feature, scenario, format, args...)

		return
	}

	line := state.file.StepLine(feature, scenario, step.Keyword, step.Text)

	c.report.Errorf(rule, state.file.Path, line, format, args...)
}

func (c *compiler) locate(feature, scenario string) (string, int) {
	state := c.services[feature]
	if state == nil {
		return "", 0
	}

	if scenario == "" {
		return state.file.Path, state.file.FeatureLine(feature)
	}

	return state.file.Path, state.file.ScenarioLine(feature, scenario)
}

func describeCycle(cycle []model.Ref) string {
	parts := make([]string, 0, len(cycle)+1)

	for _, ref := range cycle {
		parts = append(parts, fmt.Sprintf("%s %s", ref.Kind, ref.ID))
	}

	parts = append(parts, fmt.Sprintf("%s %s", cycle[0].Kind, cycle[0].ID))

	return strings.Join(parts, " -> ")
}

func messageRef(kind model.NodeKind, id string) model.Ref {
	return model.Ref{Kind: kind, ID: id}
}

func edgeKey(edge model.Edge) string {
	return fmt.Sprintf("%s|%s %s|%s %s|%s", edge.Kind, edge.From.Kind, edge.From.ID, edge.To.Kind, edge.To.ID, edge.Via)
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))

	for key := range values {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	return keys
}

func sortedUnique(values []string) []string {
	result := slices.Clone(values)
	slices.Sort(result)

	return slices.Compact(result)
}
