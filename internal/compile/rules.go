package compile

import (
	"fmt"
	"strings"
)

type Rule struct {
	ID    string
	Title string
	Hint  string
}

var Rules = []Rule{
	{ID: "P01", Title: "File layout", Hint: "Context files live at model/<group>/<context>.gfl, flows at model/flows/<flow>.gfl."},
	{ID: "P02", Title: "Context is declared", Hint: "The Domain id must be a context of blueprint.yaml and the group folder must be its group."},
	{ID: "P03", Title: "Context file has services", Hint: "A context file declares at least one service."},
	{ID: "P04", Title: "Context metadata", Hint: "A Domain carries @description and no other metadata. Teams and versions live in blueprint.yaml."},
	{ID: "P05", Title: "Kind fits the file", Hint: "Only flows live under model/flows/, only services under a group folder."},
	{ID: "P06", Title: "Flow file name", Hint: "A flow feature X lives in model/flows/<kebab of X>.gfl."},
	{ID: "P07", Title: "Domain comes first", Hint: "The Domain statement opens the file, before the first Feature."},
	{ID: "P10", Title: "Service kind", Hint: "Every feature carries @kind: aggregate, saga, policy, projection, gateway, external or flow."},
	{ID: "P11", Title: "Feature metadata", Hint: "Only the metadata of the kind is allowed: see the metadata table of the guide."},
	{ID: "P12", Title: "Description", Hint: "Every feature has a Description of one or two sentences."},
	{ID: "P13", Title: "Identifiers", Hint: "Feature, entity and actor ids are PascalCase, data store ids are kebab-case."},
	{ID: "P14", Title: "Data store roles", Hint: "A data store is either an event store or a read store, never both."},
	{ID: "G20", Title: "Aggregate scenarios", Hint: "An aggregate has at least one @decision scenario and one @lifecycle scenario, and no @trigger scenario."},
	{ID: "G21", Title: "Reactor scenarios", Hint: "A saga or policy has at least one @trigger scenario and nothing else."},
	{ID: "G22", Title: "No scenarios elsewhere", Hint: "Projections, gateways, external systems and flows carry no decision, trigger or lifecycle scenario."},
	{ID: "G23", Title: "Decision grammar", Hint: "When the command \"x\" is dispatched. Then either the events \"a, b\" are recorded or the command \"x\" is rejected with \"Reason\"."},
	{ID: "G24", Title: "Trigger grammar", Hint: "When the event \"x\" is observed. Then events are recorded, commands are dispatched or a query is consulted. At least one step acts."},
	{ID: "G25", Title: "Lifecycle table", Hint: "One @lifecycle scenario with a table of the columns from, command, event, to. Every decision branch appears exactly once."},
	{ID: "G26", Title: "Flow variant", Hint: "A flow scenario carries exactly one of @happy-path, @exception, @compensation, @alternative and starts with a dispatched command."},
	{ID: "G27", Title: "Step wording", Hint: "Steps use the seven step forms of the guide and nothing else. Every action is a command, every fact an event, every read a query."},
	{ID: "N30", Title: "Command names", Hint: "A command is <namespace>.<verb>[_object]: the first word is an action verb of model/vocabulary.yaml."},
	{ID: "N31", Title: "Event names", Hint: "An event is <namespace>.<subject>_<past participle>: the last word is the past participle of an action verb."},
	{ID: "N32", Title: "Query names", Hint: "A query is <namespace>.<read verb>[_qualifier]: the first word is a read verb of model/vocabulary.yaml."},
	{ID: "N33", Title: "Message ids", Hint: "A message id is lowercase words joined by underscores with exactly one dot. Ids are unique across all kinds."},
	{ID: "N34", Title: "One namespace per owner", Hint: "All commands an aggregate handles and all events it records share one namespace."},
	{ID: "N35", Title: "Every action leaves a fact", Hint: "A decision that records events records at least one event carrying the past participle of the command verb."},
	{ID: "N36", Title: "Rejection reasons", Hint: "A rejection reason is a PascalCase code, for example InsufficientStock."},
	{ID: "S50", Title: "Message exists", Hint: "Every message id used in a step or a relationship is declared somewhere in the model."},
	{ID: "S51", Title: "Relationship target", Hint: "ListensFrom names the producer, EmitsTo the handler, ProvidesTo an asker. See the relationship table of the guide."},
	{ID: "S52", Title: "One handler per command", Hint: "Exactly one aggregate decides a command."},
	{ID: "S53", Title: "One producer per event", Hint: "Exactly one service records an event."},
	{ID: "S54", Title: "One owner per query", Hint: "Exactly one projection provides a query."},
	{ID: "S55", Title: "Relationships by kind", Hint: "Only ListensFrom, EmitsTo and ProvidesTo exist, each with its constraint, and only projections, gateways and external systems carry them."},
	{ID: "S56", Title: "No unreachable command", Hint: "A gateway, an external system or a trigger dispatches every command."},
	{ID: "S57", Title: "No orphan event", Hint: "A trigger, a projection or an external system consumes every event."},
	{ID: "S58", Title: "Answered query", Hint: "A projection feeds every query from events, and a gateway, an external system or a trigger asks for it."},
	{ID: "S60", Title: "Flow hops", Hint: "Every hop between two flow steps is a declared edge: produces, triggers, projects, or a handover from a query to a command through one gateway."},
	{ID: "S61", Title: "Causality cycle", Hint: "A command and event cycle through triggers is usually an unintended loop. Compensation closes a flow, it does not reopen it."},
	{ID: "S62", Title: "Duplicate edge", Hint: "An edge is declared once. Remove the repeated declaration."},
}

func RulesMarkdown() string {
	var table strings.Builder

	table.WriteString("| Rule | Title | What it checks |\n| ---- | ----- | -------------- |\n")

	for _, rule := range Rules {
		fmt.Fprintf(&table, "| %s | %s | %s |\n", rule.ID, rule.Title, rule.Hint)
	}

	return table.String()
}
