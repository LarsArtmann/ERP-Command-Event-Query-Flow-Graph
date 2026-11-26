package lint

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/compile"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/finding"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/manifest"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/universe"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/vocabulary"
)

const (
	manifestFile   = "blueprint.yaml"
	vocabularyFile = "model/vocabulary.yaml"
	mergedFile     = "erp.gfl"
	eventsFile     = "event-universe.json"
	ruleGFL        = "G00"
)

type Options struct {
	Root  string
	Build string
	GFL   gflsrc.Runner
	NoGFL bool
}

type Outcome struct {
	Manifest  manifest.Manifest
	Sources   gflsrc.Sources
	Lexicon   vocabulary.Lexicon
	Universe  universe.Universe
	Model     model.Model
	Report    finding.Report
	GFLOutput string
}

func Run(ctx context.Context, opts Options) (Outcome, error) {
	outcome := Outcome{}
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return outcome, err
	}

	outcome.Manifest, err = manifest.Load(filepath.Join(root, manifestFile))
	if err != nil {
		return outcome, err
	}

	outcome.Lexicon, err = vocabulary.Load(filepath.Join(root, vocabularyFile))
	if err != nil {
		return outcome, err
	}

	outcome.Sources, err = gflsrc.Load(root)
	if err != nil {
		return outcome, err
	}

	var universeFindings []finding.Finding

	outcome.Universe, universeFindings = universe.Load(root)

	if err := os.MkdirAll(opts.Build, 0o750); err != nil {
		return outcome, err
	}

	document, validated, err := readDocument(ctx, opts, outcome.Sources)
	if err != nil {
		return outcome, err
	}

	if validated != "" {
		outcome.Report.Add(finding.Finding{Rule: ruleGFL, Severity: finding.Error, File: mergedFile, Message: validated})

		return outcome, nil
	}

	if err := outcome.Sources.Attach(document); err != nil {
		return outcome, err
	}

	result := compile.Compile(compile.Input{Manifest: outcome.Manifest, Sources: outcome.Sources, Lexicon: outcome.Lexicon})

	outcome.Model = result.Model
	outcome.Report.Merge(result.Report)
	outcome.Report.Merge(finding.Report{Findings: universeFindings})
	outcome.Report.Merge(checkSchemas(outcome.Model, outcome.Universe, root))
	outcome.Report.Merge(checkEvents(ctx, opts, outcome.Model, &outcome))

	outcome.Report.Sort()

	return outcome, nil
}

func readDocument(ctx context.Context, opts Options, sources gflsrc.Sources) (gflsrc.Document, string, error) {
	merged := filepath.Join(opts.Build, mergedFile)

	if err := os.WriteFile(merged, sources.Merged(), 0o640); err != nil {
		return gflsrc.Document{}, "", err
	}

	_, err := opts.GFL.Validate(ctx, merged, "")
	if err != nil {
		return gflsrc.Document{}, firstLines(err.Error()), nil
	}

	document, err := opts.GFL.ExportJSON(ctx, merged)
	if err != nil {
		return gflsrc.Document{}, firstLines(err.Error()), nil
	}

	return document, "", nil
}

func firstLines(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	const keep = 40

	return strings.Join(lines[:min(len(lines), keep)], "\n")
}

func checkSchemas(m model.Model, u universe.Universe, root string) finding.Report {
	var report finding.Report

	known := map[model.Ref]bool{}

	for _, message := range m.Messages {
		ref := model.Ref{Kind: message.Kind, ID: message.ID}
		known[ref] = true

		schema, ok := u.Get(ref)
		if !ok {
			report.Errorf("C70", schemaPath(ref), 0, "%s %s has no schema: write %s", message.Kind, message.ID, schemaPath(ref))

			continue
		}

		if schema.ExamplePath == "" {
			report.Errorf("C70", examplePath(ref), 0, "%s %s has no example: write %s", message.Kind, message.ID, examplePath(ref))

			continue
		}

		for _, problem := range universe.ValidateExample(root, schema) {
			report.Errorf("C73", examplePath(ref), 0, "%s %s: %s", message.Kind, message.ID, problem)
		}
	}

	for _, ref := range u.Refs() {
		if !known[ref] {
			schema, _ := u.Get(ref)

			report.Errorf("C74", schema.Path, 0, "schema for %s %s, which the model does not declare", ref.Kind, ref.ID)
		}
	}

	return report
}

func schemaPath(ref model.Ref) string {
	return fmt.Sprintf("schemas/%s/%s/schema.json", folderOf(ref.Kind), ref.ID)
}

func examplePath(ref model.Ref) string {
	return fmt.Sprintf("schemas/%s/%s/example.json", folderOf(ref.Kind), ref.ID)
}

func folderOf(kind model.NodeKind) string {
	switch kind {
	case model.KindEvent:
		return "events"
	case model.KindQuery:
		return "queries"
	default:
		return "commands"
	}
}

func checkEvents(ctx context.Context, opts Options, m model.Model, outcome *Outcome) finding.Report {
	var report finding.Report

	events := make([]string, 0, 256)

	for _, message := range m.Messages {
		if message.Kind == model.KindEvent {
			events = append(events, message.ID)
		}
	}

	if len(events) == 0 {
		return report
	}

	slices.Sort(events)

	if err := writeEvents(filepath.Join(opts.Build, eventsFile), m.System.Name, events); err != nil {
		report.Errorf(ruleGFL, eventsFile, 0, "write event universe: %v", err)

		return report
	}

	validation, err := opts.GFL.Validate(ctx, filepath.Join(opts.Build, mergedFile), filepath.Join(opts.Build, eventsFile))
	if err != nil {
		report.Errorf(ruleGFL, eventsFile, 0, "event drift gate: %s\n%s", err.Error(), validation.Output)

		return report
	}

	outcome.GFLOutput = validation.Output

	return report
}

func writeEvents(path, system string, events []string) error {
	data, err := marshalEvents(system, events)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o640)
}

func marshalEvents(system string, events []string) ([]byte, error) {
	var buffer strings.Builder

	buffer.WriteString("{\n  \"system\": ")
	buffer.WriteString(quote(system))
	buffer.WriteString(",\n  \"events\": [\n")

	for i, event := range events {
		if i > 0 {
			buffer.WriteString(",\n")
		}

		buffer.WriteString("    ")
		buffer.WriteString(quote(event))
	}

	buffer.WriteString("\n  ]\n}\n")

	return []byte(buffer.String()), nil
}

func quote(value string) string {
	return fmt.Sprintf("%q", value)
}
