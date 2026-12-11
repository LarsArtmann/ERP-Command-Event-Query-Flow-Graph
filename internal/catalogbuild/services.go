package catalogbuild

import (
	"encoding/json/jsontext"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/palette"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/universe"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

func (b *builder) addServices() {
	for _, service := range b.sortedServices() {
		b.addService(service)
	}
}

func (b *builder) sortedServices() []model.Service {
	services := slices.Clone(b.options.Model.Services)
	slices.SortFunc(services, func(a, c model.Service) int { return strings.Compare(naming.Kebab(a.ID), naming.Kebab(c.ID)) })

	return services
}

func (b *builder) addService(service model.Service) {
	id := catalog.ServiceID(naming.Kebab(service.ID))
	team := b.teamOfContext(service.Context)
	swatch := palette.Of(string(service.Kind))

	b.inner.AddService(id, naming.Title(service.ID), b.options.Versions.Service, service.Summary)

	options := []catalog.ServiceOption{
		catalog.ServiceOwners(team),
		catalog.ServiceBadges(kindBadge(string(service.Kind), swatch)),
	}

	switch service.Kind {
	case model.Aggregate:
		options = append(options,
			catalog.ServiceWritesTo(catalog.DataStoreID(service.Store)),
			catalog.ServiceEntities(naming.Kebab(service.Entity)),
		)
	case model.Projection:
		options = append(options, catalog.ServiceReadsFrom(catalog.DataStoreID(service.Store)))
	case model.External:
		options = append(options, catalog.ServiceExternalSystem())
	case model.Saga, model.Policy, model.Gateway, model.FlowKind:
	}

	b.inner.ConfigureService(id, options...)
	b.registerMessages(service, id)
}

func (b *builder) registerMessages(service model.Service, id catalog.ServiceID) {
	registry := b.inner.Registry()

	for _, message := range b.options.Model.Messages {
		roles := b.roles(service, message)

		if len(roles) == 0 {
			continue
		}

		schema, _ := b.options.Universe.Get(model.Ref{Kind: message.Kind, ID: message.ID})

		for _, direction := range roles {
			registered := b.message(message, schema, direction)
			registry.AddService(catalog.Service{ID: id})

			switch message.Kind {
			case model.KindEvent:
				registry.AddEvent(id, registered)
			case model.KindQuery:
				registry.AddQuery(id, registered)
			default:
				registry.AddCommand(id, registered)
			}
		}
	}
}

func (b *builder) roles(service model.Service, message model.Message) []catalog.Direction {
	handled := message.Owner == service.ID
	used := slices.Contains(message.Users, service.ID)

	switch message.Kind {
	case model.KindCommand, model.KindQuery:
		if handled {
			return []catalog.Direction{catalog.Receives}
		}

		if used {
			return []catalog.Direction{catalog.Sends}
		}
	case model.KindEvent:
		if handled && used {
			return []catalog.Direction{catalog.Sends, catalog.Receives}
		}

		if handled {
			return []catalog.Direction{catalog.Sends}
		}

		if used {
			return []catalog.Direction{catalog.Receives}
		}
	}

	return nil
}

func (b *builder) message(message model.Message, schema universe.Message, direction catalog.Direction) catalog.Message {
	owners := catalogServiceIDs(message.Users)
	handler := catalog.ServiceID(naming.Kebab(message.Owner))

	producers, consumers := owners, []catalog.ServiceID{handler}
	if message.Kind == model.KindEvent {
		producers, consumers = []catalog.ServiceID{handler}, owners
	}

	team := b.teamOfService(message.Owner)

	return catalog.Message{
		Kind:      catalogKind(message.Kind),
		ID:        catalog.MessageID(message.ID),
		Name:      catalog.Name(universe.DisplayTitle(message.Kind, schema)),
		Version:   catalog.Version(b.options.Versions.Message),
		Summary:   catalog.Summary(schema.Summary),
		Schema:    schema.Schema,
		Direction: direction,
		Examples:  examples(schema.Example),
		Owners:    []string{team},
		Producers: producers,
		Consumers: consumers,
	}
}

func catalogServiceIDs(ids []string) []catalog.ServiceID {
	result := make([]catalog.ServiceID, 0, len(ids))

	for _, id := range ids {
		result = append(result, catalog.ServiceID(naming.Kebab(id)))
	}

	slices.Sort(result)

	return result
}

func catalogKind(kind model.NodeKind) catalog.MessageKind {
	switch kind {
	case model.KindEvent:
		return catalog.EventMessage
	case model.KindQuery:
		return catalog.QueryMessage
	default:
		return catalog.CommandMessage
	}
}

func examples(raw []byte) []jsontext.Value {
	if len(raw) == 0 {
		return nil
	}

	return []jsontext.Value{jsontext.Value(raw)}
}
