package compile

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
)

var (
	pascalPattern = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	kebabPattern  = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
)

const (
	metadataKind    = "kind"
	metadataEntity  = "entity"
	metadataStore   = "data-store"
	metadataActor   = "actor"
	metadataTitle   = "title"
	metadataSummary = "description"
	flowsDirectory  = "flows"
	modelDirectory  = "model"
	newState        = "(new)"
)

type storeRole int

const (
	storeEvent storeRole = iota + 1
	storeRead
)

var storeRoleNames = map[storeRole]string{
	storeEvent: "an event store",
	storeRead:  "a read store",
}

var allowedMetadata = map[model.ServiceKind][]string{
	model.Aggregate:  {metadataKind, metadataEntity, metadataStore},
	model.Saga:       {metadataKind},
	model.Policy:     {metadataKind},
	model.Projection: {metadataKind, metadataStore},
	model.Gateway:    {metadataKind, metadataActor},
	model.External:   {metadataKind},
	model.FlowKind:   {metadataKind, metadataTitle},
}

var serviceKinds = []model.ServiceKind{
	model.Aggregate, model.Saga, model.Policy, model.Projection, model.Gateway, model.External, model.FlowKind,
}

func (c *compiler) collectServices() {
	c.model.System = c.input.Manifest.System
	c.model.Teams = c.input.Manifest.Teams
	c.model.Groups = c.input.Manifest.Groups
	c.model.Contexts = c.input.Manifest.Contexts

	for index := range c.input.Sources.Files {
		file := &c.input.Sources.Files[index]

		if file.Domain != "" {
			c.contextFile(file)

			continue
		}

		c.flowFile(file)
	}
}

func (c *compiler) contextFile(file *gflsrc.File) {
	context, known := c.input.Manifest.Context(file.Domain)
	if !known {
		c.report.Errorf("P01", file.Path, file.DomainLine,
			"Domain %s is not a context of blueprint.yaml", file.Domain)

		return
	}

	expected := filepath.ToSlash(filepath.Join(modelDirectory, context.Group, naming.Kebab(context.ID)+".gfl"))
	if file.Path != expected {
		c.report.Hint("P02", file.Path, file.DomainLine,
			"Move the file to "+expected,
			"Domain %s belongs to group %s, so it lives at %s", file.Domain, context.Group, expected)
	}

	c.checkContextMetadata(file, context)

	if len(file.Features) == 0 {
		c.report.Errorf("P03", file.Path, file.DomainLine, "%s declares no service", file.Domain)

		return
	}

	c.checkDomainFirst(file)

	for _, feature := range file.Features {
		c.addService(file, feature, context)
	}
}

func (c *compiler) checkContextMetadata(file *gflsrc.File, context model.Context) {
	for _, item := range file.DomainMeta {
		if item.Key != metadataSummary {
			c.report.Hint("P04", file.Path, file.DomainLine,
				"Keep only @description on the Domain: teams and versions live in blueprint.yaml",
				"unknown Domain metadata @%s on %s", item.Key, file.Domain)
		}
	}

	domain := gflsrc.Domain{Name: file.Domain, Metadata: file.DomainMeta}
	summary, ok := domain.Meta(metadataSummary)
	if !ok || summary == "" {
		c.report.Errorf("P04", file.Path, file.DomainLine, "Domain %s has no @description", file.Domain)

		return
	}

	c.checkMDX("P04", file.Path, file.DomainLine, summary, "the description of Domain "+file.Domain)
	c.setContextSummary(context.ID, summary)
}

func (c *compiler) setContextSummary(contextID, summary string) {
	for index := range c.model.Contexts {
		if c.model.Contexts[index].ID == contextID {
			c.model.Contexts[index].Summary = summary

			return
		}
	}
}

func (c *compiler) checkDomainFirst(file *gflsrc.File) {
	for _, line := range file.FeatureLines {
		if file.DomainLine > line {
			c.report.Errorf("P07", file.Path, file.DomainLine, "the Domain statement must come before the first Feature")

			return
		}
	}
}

func (c *compiler) flowFile(file *gflsrc.File) {
	directory := filepath.ToSlash(filepath.Dir(file.Path))
	if directory != modelDirectory+"/"+flowsDirectory {
		c.report.Errorf("P01", file.Path, 1,
			"%s has no Domain statement, so it is a flow and belongs in model/%s/", file.Path, flowsDirectory)

		return
	}

	if len(file.Features) != 1 {
		c.report.Errorf("P06", file.Path, 1, "a flow file holds exactly one flow, this one holds %d", len(file.Features))
	}

	for _, feature := range file.Features {
		kind, known := c.serviceKind(file, feature)
		if !known || kind != model.FlowKind {
			if known {
				c.report.Errorf("P05", file.Path, file.FeatureLine(feature.ID),
					"%s is a %s, only flows live in model/flows/", feature.ID, kind)
			}

			continue
		}

		c.checkFlowFile(file, feature)
	}
}

func (c *compiler) checkFlowFile(file *gflsrc.File, feature gflsrc.Feature) {
	line := file.FeatureLine(feature.ID)
	kebab := naming.Kebab(feature.ID)

	if filepath.Base(file.Path) != kebab+".gfl" {
		c.report.Hint("P06", file.Path, line,
			"Rename the file to "+kebab+".gfl",
			"flow %s must live in %s.gfl", feature.ID, kebab)
	}

	c.checkMetadata(feature, model.FlowKind, file.Path, line)
	c.checkDescription(feature, file.Path, line)

	title, _ := feature.Meta(metadataTitle)
	if title == "" {
		c.report.Errorf("P11", file.Path, line, "flow %s has no @title", feature.ID)
	}

	c.checkMDX("P11", file.Path, line, title, "the title of flow "+feature.ID)

	c.add(&serviceState{
		info:    model.Service{ID: feature.ID, Kind: model.FlowKind, Summary: strings.TrimSpace(feature.Description)},
		file:    *file,
		feature: feature,
		flow:    &model.Flow{ID: feature.ID, Title: title, Summary: strings.TrimSpace(feature.Description)},
	})
}

func (c *compiler) serviceKind(file *gflsrc.File, feature gflsrc.Feature) (model.ServiceKind, bool) {
	value, ok := feature.Meta(metadataKind)
	if !ok || value == "" {
		c.report.Errorf("P10", file.Path, file.FeatureLine(feature.ID), "%s has no @kind", feature.ID)

		return "", false
	}

	kind := model.ServiceKind(value)
	if !slices.Contains(serviceKinds, kind) {
		c.report.Hint("P10", file.Path, file.FeatureLine(feature.ID),
			"Use one of: aggregate, saga, policy, projection, gateway, external, flow",
			"%s has unknown @kind %q", feature.ID, value)

		return "", false
	}

	return kind, true
}

func (c *compiler) addService(file *gflsrc.File, feature gflsrc.Feature, context model.Context) {
	kind, known := c.serviceKind(file, feature)
	if !known {
		return
	}

	line := file.FeatureLine(feature.ID)

	if kind == model.FlowKind {
		c.report.Errorf("P05", file.Path, line, "%s is a flow and belongs in model/flows/", feature.ID)

		return
	}

	c.checkMetadata(feature, kind, file.Path, line)
	c.checkDescription(feature, file.Path, line)
	c.checkIdentifier("service id", feature.ID, pascalPattern, file.Path, line, "P13")

	state := &serviceState{
		info: model.Service{
			ID:      feature.ID,
			Context: context.ID,
			Kind:    kind,
			Summary: strings.TrimSpace(feature.Description),
		},
		file:    *file,
		feature: feature,
	}

	switch kind {
	case model.Aggregate:
		state.info.Entity, _ = feature.Meta(metadataEntity)
		state.info.Store, _ = feature.Meta(metadataStore)
		c.checkAggregate(state.info, file.Path, line)
	case model.Projection:
		state.info.Store, _ = feature.Meta(metadataStore)
		c.checkStore(state.info, file.Path, line, storeRead)
	case model.Gateway:
		state.info.Actors = c.checkActors(feature, file.Path, line)
	case model.Saga, model.Policy, model.External:
	}

	c.add(state)
}

func (c *compiler) checkMetadata(feature gflsrc.Feature, kind model.ServiceKind, file string, line int) {
	for _, key := range feature.MetadataKeys() {
		if key == metadataSummary || slices.Contains(allowedMetadata[kind], key) {
			continue
		}

		c.report.Hint("P11", file, line,
			"Allowed for a "+string(kind)+": "+strings.Join(prefixAll(allowedMetadata[kind]), ", "),
			"%s: @%s is not metadata of a %s", feature.ID, key, kind)
	}
}

func (c *compiler) checkDescription(feature gflsrc.Feature, file string, line int) {
	summary := strings.TrimSpace(feature.Description)
	if summary == "" {
		c.report.Errorf("P12", file, line, "%s has no Description", feature.ID)

		return
	}

	c.checkMDX("P12", file, line, summary, "the description of "+feature.ID)
}

func (c *compiler) checkAggregate(service model.Service, file string, line int) {
	if service.Entity == "" {
		c.report.Errorf("P11", file, line, "aggregate %s has no @entity", service.ID)
	} else {
		c.checkIdentifier("entity id", service.Entity, pascalPattern, file, line, "P13")
	}

	c.checkStore(service, file, line, storeEvent)
}

func (c *compiler) checkStore(service model.Service, file string, line int, role storeRole) {
	if service.Store == "" {
		c.report.Errorf("P11", file, line, "%s %s has no @data-store", service.Kind, service.ID)

		return
	}

	c.checkIdentifier("data store id", service.Store, kebabPattern, file, line, "P13")
	c.recordStore(service.Store, role, service.ID, file, line)
}

func (c *compiler) checkActors(feature gflsrc.Feature, file string, line int) []string {
	value, ok := feature.Meta(metadataActor)
	if !ok || value == "" {
		c.report.Errorf("P11", file, line, "gateway %s has no @actor", feature.ID)

		return nil
	}

	actors := gflsrc.SplitList(value)

	for _, actor := range actors {
		c.checkIdentifier("actor id", actor, pascalPattern, file, line, "P13")
	}

	return actors
}

func (c *compiler) checkIdentifier(label, value string, pattern *regexp.Regexp, file string, line int, rule string) {
	if !pattern.MatchString(value) {
		c.report.Errorf(rule, file, line, "%s %s does not match %s", label, value, pattern.String())
	}
}

func (c *compiler) checkMDX(rule, file string, line int, text, what string) {
	for _, forbidden := range []string{"<", "{", "}"} {
		if strings.Contains(text, forbidden) {
			c.report.Hint(rule, file, line,
				"Remove the character from the text, it breaks the MDX pages of the catalog",
				"%s contains %q", what, forbidden)
		}
	}
}

func prefixAll(values []string) []string {
	result := make([]string, 0, len(values))

	for _, value := range values {
		result = append(result, "@"+value)
	}

	return result
}
