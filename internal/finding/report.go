package finding

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

type Summary struct {
	Errors   int
	Warnings int
}

func Fprint(w io.Writer, report Report, hints map[string]string) Summary {
	summary := Summary{Errors: len(report.Errors()), Warnings: len(report.Warnings())}

	if len(report.Findings) == 0 {
		return summary
	}

	byRule := map[string]int{}

	for _, item := range report.Findings {
		byRule[item.Rule]++
	}

	for _, item := range report.Findings {
		where := item.Location()

		fmt.Fprintf(w, "%s  %s  %s\n", where, severityMark(item.Severity), item.Rule)
		writeIndented(w, item.Message, "    ")

		if hint, ok := hints[item.Rule]; ok && hint != "" {
			writeIndented(w, "hint: "+hint, "    ")
		}
	}

	fmt.Fprintf(w, "\n%d error(s), %d warning(s)", summary.Errors, summary.Warnings)

	if len(byRule) > 0 {
		fmt.Fprintf(w, " by rule: %s", ruleCounts(byRule))
	}

	fmt.Fprintln(w)

	return summary
}

func (f Finding) Location() string {
	if f.File == "" {
		return "(model)"
	}

	if f.Line > 0 {
		return fmt.Sprintf("%s:%d", f.File, f.Line)
	}

	return f.File
}

func severityMark(severity Severity) string {
	if severity == Warning {
		return "warning"
	}

	return "error"
}

func writeIndented(w io.Writer, text, indent string) {
	for _, line := range strings.Split(text, "\n") {
		fmt.Fprintln(w, indent+line)
	}
}

func ruleCounts(byRule map[string]int) string {
	keys := make([]string, 0, len(byRule))

	for rule := range byRule {
		keys = append(keys, rule)
	}

	slices.Sort(keys)
	parts := make([]string, 0, len(keys))

	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", key, byRule[key]))
	}

	return strings.Join(parts, " ")
}
