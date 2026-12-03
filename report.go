package apibreakingchangepolicy

import (
	"encoding/json"
	"fmt"
	"strings"
)

// JSON renders the report as indented JSON with a trailing newline.
func (r Report) JSON() ([]byte, error) {
	out, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, newError(CodeIO, "cannot encode the report")
	}
	return append(out, '\n'), nil
}

func oneLine(text string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(text)
}

func cell(text string) string {
	return strings.ReplaceAll(oneLine(text), "|", `\|`)
}

func yesNo(flag bool) string {
	if flag {
		return "yes"
	}
	return "no"
}

// Markdown renders the report as a Markdown document.
func (r Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# API change policy report\n\n")
	fmt.Fprintf(&b, "Changes: %d (breaking %d, risky %d, safe %d). Findings: %d.\n\n", r.Summary.Changes, r.Summary.Breaking, r.Summary.Risky, r.Summary.Safe, r.Summary.Findings)
	b.WriteString("## Verdicts\n\n")
	if len(r.Verdicts) == 0 {
		b.WriteString("None.\n\n")
	} else {
		b.WriteString("| # | Id | Kind | Target | Verdict | Strategy |\n")
		b.WriteString("|---|----|------|--------|---------|----------|\n")
		for _, v := range r.Verdicts {
			fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s |\n", v.Change, cell(v.ID), cell(v.Kind), cell(v.Target), v.Verdict, cell(v.Strategy))
		}
		b.WriteString("\n")
	}
	b.WriteString("## Findings\n\n")
	if len(r.Findings) == 0 {
		b.WriteString("None.\n\n")
	} else {
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "- %s (%s) change %d, %s: %s\n", f.Rule, f.Severity, f.Change, oneLine(f.ID), oneLine(f.Message))
		}
		b.WriteString("\n")
	}
	b.WriteString("## Policy\n\n")
	fmt.Fprintf(&b, "- Minimum deprecation period: %d days\n", r.Policy.MinDeprecationDays)
	fmt.Fprintf(&b, "- Versioning scheme: %s\n", r.Policy.Versioning)
	fmt.Fprintf(&b, "- Sunset header required: %s\n\n", yesNo(r.Policy.RequireSunsetHeader))
	b.WriteString("## Deprecation schedule and notices\n\n")
	if len(r.Notices) == 0 {
		b.WriteString("None.\n")
	}
	for _, notice := range r.Notices {
		b.WriteString("- " + oneLine(notice) + "\n")
	}
	return b.String()
}
