package catalogbuild

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

type storeView struct {
	ID      string
	Summary string
	Event   bool
	Team    string
}

type entityView struct {
	Entity    catalog.Entity
	Aggregate model.Service
}

func (b *builder) stores() []storeView {
	eventOwners := map[string][]model.Service{}
	readOwners := map[string][]model.Service{}
	teams := map[string]string{}

	for _, service := range b.options.Model.Services {
		if service.Store == "" {
			continue
		}

		if service.Kind == model.Aggregate {
			eventOwners[service.Store] = append(eventOwners[service.Store], service)
		} else {
			readOwners[service.Store] = append(readOwners[service.Store], service)
		}

		if _, taken := teams[service.Store]; !taken {
			teams[service.Store] = b.teamOfContext(service.Context)
		}
	}

	ids := append(sortedKeys(eventOwners), sortedKeys(readOwners)...)
	slices.Sort(ids)

	stores := make([]storeView, 0, len(ids))

	for _, id := range ids {
		isEvent := len(eventOwners[id]) > 0

		stores = append(stores, storeView{
			ID:      id,
			Summary: storeSummary(id, eventOwners[id], readOwners[id]),
			Event:   isEvent,
			Team:    teams[id],
		})
	}

	return stores
}

func storeSummary(id string, events, reads []model.Service) string {
	if len(events) > 0 {
		return "Append-only journal of the event streams of " + joinTitles(events) + "."
	}

	return "Read model of " + joinTitles(reads) + ", built from the events it listens to."
}

func joinTitles(services []model.Service) string {
	titles := make([]string, 0, len(services))

	for _, service := range services {
		titles = append(titles, naming.Title(service.ID))
	}

	slices.Sort(titles)

	return strings.Join(titles, ", ")
}

func (b *builder) entities() []catalog.Entity {
	var views []entityView
	seen := map[string]bool{}

	for _, service := range b.sortedServices() {
		if service.Kind != model.Aggregate || service.Entity == "" || seen[service.Entity] {
			continue
		}

		seen[service.Entity] = true
		views = append(views, entityView{Aggregate: service})
	}

	result := make([]catalog.Entity, 0, len(views))

	for _, view := range views {
		result = append(result, b.entity(view))
	}

	return result
}

func (b *builder) entity(view entityView) catalog.Entity {
	service := view.Aggregate
	entity := catalog.Entity{
		ID:            catalog.EntityID(naming.Kebab(service.Entity)),
		Name:          catalog.Name(naming.Title(service.Entity)),
		Version:       catalog.Version(b.options.Versions.Service),
		Summary:       catalog.Summary(fmt.Sprintf("The %s aggregate root, owned by %s.", strings.ToLower(naming.Title(service.Entity)), naming.Title(service.ID))),
		AggregateRoot: true,
		Identifier:    naming.LowerFirst(service.Entity) + "Id",
		Owners:        []string{b.teamOfContext(service.Context)},
	}

	createdBy := b.creatingEvent(service.ID)
	if createdBy == "" {
		return entity
	}

	schema, ok := b.options.Universe.Get(model.Ref{Kind: model.KindEvent, ID: createdBy})
	if !ok || schema.Schema == nil {
		return entity
	}

	names := make([]string, 0, len(schema.Schema.Properties))

	for name := range schema.Schema.Properties {
		names = append(names, name)
	}

	slices.Sort(names)

	for _, name := range names {
		property := schema.Schema.Properties[name]

		entity.Properties = append(entity.Properties, catalog.EntityProperty{
			Name:        catalog.Name(name),
			Type:        string(property.Type),
			Required:    slices.Contains(schema.Schema.Required, name),
			Description: property.Description,
		})
	}

	return entity
}

func (b *builder) creatingEvent(service string) string {
	for _, lifecycle := range b.options.Model.Lifecycles {
		if lifecycle.Service != service {
			continue
		}

		for _, transition := range lifecycle.Transitions {
			if transition.From == "(new)" {
				return transition.Event
			}
		}
	}

	return ""
}

func (b *builder) teamOfContext(context string) string {
	for _, item := range b.options.Model.Contexts {
		if item.ID == context {
			return item.Team
		}
	}

	return ""
}

func (b *builder) teamOfService(service string) string {
	for _, item := range b.options.Model.Services {
		if item.ID == service {
			return b.teamOfContext(item.Context)
		}
	}

	return ""
}

func badge(content, color string) catalog.Badge {
	return catalog.Badge{Content: content, BackgroundColor: catalog.Color(color), TextColor: catalog.Color("white")}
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

func variantColor(kind model.VariantKind) string {
	switch kind {
	case model.HappyPath:
		return "green"
	case model.Exception:
		return "red"
	case model.Compensation:
		return "amber"
	default:
		return "sky"
	}
}
