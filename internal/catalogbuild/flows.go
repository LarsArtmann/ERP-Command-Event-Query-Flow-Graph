package catalogbuild

import (
	"fmt"
	"slices"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/universe"
	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

func (b *builder) addFlows() {
	for _, flow := range b.options.Model.Flows {
		for _, variant := range flow.Variants {
			b.inner.AddFlow(b.variantFlow(flow, variant))
		}
	}
}

func (b *builder) variantFlow(flow model.Flow, variant model.Variant) catalog.Flow {
	return catalog.Flow{
		ID:      catalog.FlowID(naming.Kebab(flow.ID + "-" + variant.Name)),
		Name:    catalog.Name(flow.Title + ": " + variant.Name),
		Version: catalog.Version(b.options.Versions.Service),
		Summary: catalog.Summary(flow.Summary),
		Steps:   b.variantSteps(variant),
		Badges:  []catalog.Badge{badge(string(variant.Kind), variantColor(variant.Kind))},
	}
}

func (b *builder) variantSteps(variant model.Variant) []catalog.FlowStep {
	steps := make([]catalog.FlowStep, 0, len(variant.Steps)*2)
	decided := ""

	for _, step := range variant.Steps {
		if service, ok := b.stepService(step); ok && service.ID != decided {
			steps = append(steps, b.serviceStep(service))
			decided = service.ID
		}

		steps = append(steps, b.messageStep(step))
	}

	for index := range steps {
		steps[index].ID = catalog.FlowStepID(fmt.Sprintf("s%d", index+1))

		if index+1 < len(steps) {
			steps[index].NextStep = &catalog.FlowEdge{ID: catalog.FlowEdgeID(fmt.Sprintf("s%d", index+2))}
		}
	}

	return steps
}

func (b *builder) stepService(step model.Step) (model.Service, bool) {
	if len(step.By) == 0 {
		return model.Service{}, false
	}

	by := slices.Clone(step.By)
	slices.Sort(by)

	return b.serviceOf(by[0])
}

func (b *builder) serviceStep(service model.Service) catalog.FlowStep {
	title := naming.Title(service.ID)

	if verb := serviceVerb(service.Kind); verb != "" {
		title += " " + verb
	}

	return catalog.FlowStep{
		Title:   catalog.Title(title),
		Service: &catalog.FlowStepRef{ID: catalog.MessageID(naming.Kebab(service.ID))},
	}
}

func serviceVerb(kind model.ServiceKind) string {
	switch kind {
	case model.Gateway:
		return "submits"
	case model.Saga, model.Policy:
		return "reacts"
	case model.Aggregate:
		return "decides"
	case model.Projection:
		return "answers"
	case model.External:
		return "notifies"
	default:
		return ""
	}
}

func (b *builder) messageStep(step model.Step) catalog.FlowStep {
	kind := messageKind(step.Kind)
	schema, _ := b.options.Universe.Get(model.Ref{Kind: kind, ID: step.Message})

	title := universe.DisplayTitle(kind, schema)
	if title == "" {
		title = step.Message
	}

	message := catalog.FlowStep{
		Title:   catalog.Title(title),
		Message: &catalog.FlowStepRef{ID: catalog.MessageID(step.Message)},
	}

	if step.Rejection != "" {
		message.Summary = catalog.Summary("the command is rejected: " + step.Rejection)
	}

	return message
}

func messageKind(kind model.StepKind) model.NodeKind {
	switch kind {
	case model.EventRecorded:
		return model.KindEvent
	case model.QueryAsked:
		return model.KindQuery
	default:
		return model.KindCommand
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
