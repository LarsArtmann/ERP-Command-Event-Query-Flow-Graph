package compile

import (
	"regexp"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
)

type StepForm int

const (
	FormUnknown StepForm = iota
	FormCommandsDispatched
	FormCommandRejected
	FormEventsRecorded
	FormEventObserved
	FormQueryAsked
	FormQueryConsulted
)

type Step struct {
	Form     StepForm
	Messages []string
	Reason   string
}

type stepRule struct {
	form    StepForm
	pattern *regexp.Regexp
}

var stepRules = []stepRule{
	{FormCommandsDispatched, regexp.MustCompile(`^the commands? "([^"]+)" (?:is|are) dispatched$`)},
	{FormCommandRejected, regexp.MustCompile(`^the command "([^"]+)" is rejected with "([^"]+)"$`)},
	{FormEventsRecorded, regexp.MustCompile(`^the events? "([^"]+)" (?:is|are) recorded$`)},
	{FormEventObserved, regexp.MustCompile(`^the event "([^"]+)" is observed$`)},
	{FormQueryAsked, regexp.MustCompile(`^the query "([^"]+)" is asked$`)},
	{FormQueryConsulted, regexp.MustCompile(`^the query "([^"]+)" is consulted$`)},
}

func ParseStep(text string) Step {
	for _, rule := range stepRules {
		match := rule.pattern.FindStringSubmatch(text)
		if match == nil {
			continue
		}

		step := Step{Form: rule.form, Messages: gflsrc.SplitList(match[1])}
		if len(match) > 2 {
			step.Reason = match[2]
		}

		return step
	}

	return Step{Form: FormUnknown}
}
