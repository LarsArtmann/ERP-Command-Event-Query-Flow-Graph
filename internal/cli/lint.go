package cli

import (
	"context"
	"errors"
	"fmt"

	cmdguard "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/compile"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/finding"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/lint"
)

var errFindings = errors.New("the model has findings")

type LintFlags struct {
	Strict bool `flag:"strict" help:"fail on warnings too: the gate of the repository is zero findings"`
}

func NewLint() (cmdguard.Command[Config, LintFlags], error) {
	return cmdguard.NewCommand("lint", LintFlags{},
		func(ctx context.Context, cfg *Config, flags LintFlags) error {
			runner, err := cfg.runner()
			if err != nil {
				return err
			}

			outcome, err := lint.Run(ctx, lint.Options{Root: cfg.Root, Build: cfg.Build, GFL: runner})
			if err != nil {
				return err
			}

			return report(cfg, outcome, flags.Strict)
		},
		cmdguard.WithShort("Check the model against the profile and print every finding"),
	)
}

func report(cfg *Config, outcome lint.Outcome, strict bool) error {
	summary := finding.Fprint(stdout, outcome.Report, cfg.hints())

	if summary.Errors > 0 {
		return fmt.Errorf("%w: %d error(s), %d warning(s). The catalog is only built from a clean model", errFindings, summary.Errors, summary.Warnings)
	}

	if strict && summary.Warnings > 0 {
		return fmt.Errorf("%w: %d warning(s) and strict mode is on", errFindings, summary.Warnings)
	}

	if !cfg.Quiet {
		fmt.Fprintf(stdout, "\n%s\n", outcome.GFLOutput)
		fmt.Fprintf(stdout, "model: %d services, %d commands, %d events, %d queries, %d flows with %d variants, %d edges\n",
			countServices(outcome), countMessages(outcome, "command"), countMessages(outcome, "event"), countMessages(outcome, "query"),
			len(outcome.Model.Flows), countVariants(outcome), len(outcome.Model.Edges))
	}

	return nil
}

func countServices(outcome lint.Outcome) int {
	total := 0

	for _, service := range outcome.Model.Services {
		if service.Kind != "flow" {
			total++
		}
	}

	return total
}

func countMessages(outcome lint.Outcome, kind string) int {
	total := 0

	for _, message := range outcome.Model.Messages {
		if string(message.Kind) == kind {
			total++
		}
	}

	return total
}

func countVariants(outcome lint.Outcome) int {
	total := 0

	for _, flow := range outcome.Model.Flows {
		total += len(flow.Variants)
	}

	return total
}

type RulesFlags struct {
	Markdown bool `flag:"markdown" help:"print the rules as a Markdown table"`
}

func NewRules() (cmdguard.Command[Config, RulesFlags], error) {
	return cmdguard.NewCommand("rules", RulesFlags{},
		func(_ context.Context, _ *Config, flags RulesFlags) error {
			if flags.Markdown {
				_, err := fmt.Fprint(stdout, compile.RulesMarkdown())

				return err
			}

			for _, rule := range compile.Rules {
				fmt.Fprintf(stdout, "%s  %s\n      %s\n", rule.ID, rule.Title, rule.Hint)
			}

			return nil
		},
		cmdguard.WithShort("List every rule the linter applies"),
	)
}
