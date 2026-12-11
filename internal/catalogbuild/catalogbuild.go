package catalogbuild

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/manifest"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/palette"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/universe"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

type Options struct {
	Model    model.Model
	Universe universe.Universe
	Versions manifest.Versions
	ADRs     []catalog.ADR
	Docs     []catalog.CustomDoc
	Language map[string][]catalog.UbiquitousLanguageTerm
}

type Result struct {
	Catalog *catalog.Catalog
}

type builder struct {
	options Options
	inner   *catalog.Builder
	teams   map[string]string
}

func Build(options Options) (Result, error) {
	b := &builder{
		options: options,
		inner:   catalog.NewBuilder(options.Model.System.Name, options.Model.System.Version),
		teams:   teamNames(options.Model),
	}

	b.addTeams()
	b.addDataStores()
	b.addEntities()
	b.addServices()
	b.addDomains()
	b.addFlows()
	b.addDocs()

	built := b.inner.Build()

	if violations := built.Validate(); len(violations) > 0 {
		return Result{}, fmt.Errorf("the catalog is invalid: %s", describeViolations(violations))
	}

	return Result{Catalog: built}, nil
}

func describeViolations(violations []catalog.Violation) string {
	parts := make([]string, 0, len(violations))

	for _, violation := range violations {
		parts = append(parts, violation.Path+": "+violation.Message)
	}

	return strings.Join(parts, "; ")
}

func teamNames(m model.Model) map[string]string {
	teams := make(map[string]string, len(m.Teams))

	for _, team := range m.Teams {
		teams[team.ID] = team.Name
	}

	return teams
}

func (b *builder) addTeams() {
	for _, team := range sortedTeams(b.options.Model.Teams) {
		b.inner.AddTeam(catalog.Team{ID: catalog.TeamID(team.ID), Name: catalog.Name(team.Name), Summary: catalog.Summary(team.Summary)})
	}
}

func sortedTeams(teams []model.Team) []model.Team {
	result := slices.Clone(teams)
	slices.SortFunc(result, func(a, b model.Team) int { return strings.Compare(a.ID, b.ID) })

	return result
}

func (b *builder) addDataStores() {
	for _, store := range b.stores() {
		b.inner.AddDataStore(catalog.DataStore{
			ID:            catalog.DataStoreID(store.ID),
			Name:          catalog.Name(naming.Title(store.ID)),
			Version:       catalog.Version(b.options.Versions.Service),
			Summary:       catalog.Summary(store.Summary),
			ContainerType: "database",
			Authoritative: store.Event,
			Owners:        []string{store.Team},
		})
	}
}

func (b *builder) addEntities() {
	for _, entity := range b.entities() {
		b.inner.AddEntity(entity)
	}
}

func (b *builder) addDomains() {
	for _, group := range b.options.Model.Groups {
		serviceIDs := b.serviceIDsInContexts(groupContexts(b.options.Model, group.ID))

		b.inner.AddDomain(catalog.DomainID(group.ID), group.Name, b.options.Versions.Service, group.Summary, serviceIDs...)

		b.inner.ConfigureDomain(catalog.DomainID(group.ID),
			catalog.DomainOwners(group.Team),
			catalog.DomainSubDomains(b.contextIDs(group.ID)...),
		)

		if terms := b.options.Language[group.ID]; len(terms) > 0 {
			b.inner.ConfigureDomain(catalog.DomainID(group.ID), catalog.DomainUbiquitousLanguage(terms...))
		}
	}

	for _, context := range b.options.Model.Contexts {
		b.inner.AddDomain(catalog.DomainID(naming.Kebab(context.ID)), naming.Title(context.ID),
			b.options.Versions.Service, context.Summary, b.serviceIDs(context.ID)...)

		b.inner.ConfigureDomain(catalog.DomainID(naming.Kebab(context.ID)),
			catalog.DomainOwners(context.Team),
			catalog.DomainBadges(badge("ring "+fmt.Sprint(context.Ring), ringColor(context.Ring))),
		)
	}
}

func groupContexts(m model.Model, group string) []model.Context {
	var contexts []model.Context

	for _, context := range m.Contexts {
		if context.Group == group {
			contexts = append(contexts, context)
		}
	}

	slices.SortFunc(contexts, func(a, b model.Context) int { return strings.Compare(a.ID, b.ID) })

	return contexts
}

func (b *builder) contextIDs(group string) []catalog.DomainID {
	ids := make([]catalog.DomainID, 0, 8)

	for _, context := range groupContexts(b.options.Model, group) {
		ids = append(ids, catalog.DomainID(naming.Kebab(context.ID)))
	}

	return ids
}

func (b *builder) serviceIDs(context string) []catalog.ServiceID {
	return b.serviceIDsInContexts([]model.Context{{ID: context}})
}

func (b *builder) serviceIDsInContexts(contexts []model.Context) []catalog.ServiceID {
	wanted := make(map[string]bool, len(contexts))

	for _, context := range contexts {
		wanted[context.ID] = true
	}

	ids := make([]catalog.ServiceID, 0, 8)

	for _, service := range b.options.Model.Services {
		if wanted[service.Context] {
			ids = append(ids, catalog.ServiceID(naming.Kebab(service.ID)))
		}
	}

	slices.Sort(ids)

	return ids
}

func (b *builder) addDocs() {
	for _, adr := range b.options.ADRs {
		b.inner.AddADR(adr)
	}

	for _, doc := range b.options.Docs {
		b.inner.AddCustomDoc(doc)
	}
}

func ringColor(ring int) string {
	switch ring {
	case 1:
		return "green"
	case 2:
		return "blue"
	default:
		return "purple"
	}
}

func badge(content, color string) catalog.Badge {
	return catalog.Badge{Content: content, BackgroundColor: catalog.Color(color), TextColor: catalog.Color("white")}
}

func kindBadge(content string, swatch palette.Swatch) catalog.Badge {
	text := "white"
	if !swatch.Dark {
		text = "black"
	}

	return catalog.Badge{Content: content, BackgroundColor: catalog.Color(swatch.Name), TextColor: catalog.Color(text)}
}
