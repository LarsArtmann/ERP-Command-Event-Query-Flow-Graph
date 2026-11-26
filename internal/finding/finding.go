package finding

import (
	"cmp"
	"fmt"
	"slices"
)

type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
	Hint     string   `json:"hint,omitempty"`
}

type Report struct {
	Findings []Finding `json:"findings"`
}

func (r *Report) Add(finding Finding) {
	r.Findings = append(r.Findings, finding)
}

func (r *Report) Errorf(rule, file string, line int, format string, args ...any) {
	r.Add(Finding{Rule: rule, Severity: Error, File: file, Line: line, Message: sprintf(format, args...)})
}

func (r *Report) Warnf(rule, file string, line int, format string, args ...any) {
	r.Add(Finding{Rule: rule, Severity: Warning, File: file, Line: line, Message: sprintf(format, args...)})
}

func (r *Report) Hint(rule, file string, line int, hint, format string, args ...any) {
	r.Add(Finding{Rule: rule, Severity: Error, File: file, Line: line, Message: sprintf(format, args...), Hint: hint})
}

func (r *Report) Merge(other Report) {
	r.Findings = append(r.Findings, other.Findings...)
}

func (r Report) Errors() []Finding {
	return r.ofSeverity(Error)
}

func (r Report) Warnings() []Finding {
	return r.ofSeverity(Warning)
}

func (r Report) ofSeverity(severity Severity) []Finding {
	var found []Finding

	for _, item := range r.Findings {
		if item.Severity == severity {
			found = append(found, item)
		}
	}

	return found
}

func (r *Report) Sort() {
	slices.SortStableFunc(r.Findings, func(a, b Finding) int {
		return cmp.Or(
			cmp.Compare(a.File, b.File),
			cmp.Compare(a.Line, b.Line),
			cmp.Compare(a.Rule, b.Rule),
			cmp.Compare(a.Message, b.Message),
		)
	})
}

func (r Report) HasErrors() bool {
	return len(r.Errors()) > 0
}

func sprintf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
