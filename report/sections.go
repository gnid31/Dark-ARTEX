package report

import "strings"

// CoreReportSections are the headings a finding's detailed report must always
// contain, per the ReporterDefaultPrompt template (agent/promptcatalog.go).
//
// Dark-ARTEX enforces these so no finding is saved with a stub report. The
// template's conditional sections — "Measured impact", "Affected scope",
// "Root cause analysis" — are intentionally NOT required here, because the
// same prompt tells the writer to omit optional sections it cannot support.
var CoreReportSections = []string{
	"Overview",
	"Impact",
	"Reproduction steps",
	"Evidence",
	"PoC",
	"Remediation",
}

// MissingSections returns the CoreReportSections absent from report, matching
// Markdown ATX headings ("##", "###", …) by exact text after normalization
// (leading '#'s and surrounding space stripped, case-folded). An empty result
// means every required section is present.
//
// Exact-heading matching is deliberate: the reporter prompt specifies these
// exact headings, and matching "Impact" loosely would let "Measured impact"
// satisfy it. "## Impact" and "## Measured impact" stay distinct.
func MissingSections(report string) []string {
	present := make(map[string]bool)
	for _, line := range strings.Split(report, "\n") {
		s := strings.TrimSpace(line)
		if !strings.HasPrefix(s, "#") {
			continue
		}
		s = strings.TrimSpace(strings.TrimLeft(s, "#"))
		if s == "" {
			continue
		}
		present[strings.ToLower(s)] = true
	}
	var missing []string
	for _, want := range CoreReportSections {
		if !present[strings.ToLower(want)] {
			missing = append(missing, want)
		}
	}
	return missing
}
