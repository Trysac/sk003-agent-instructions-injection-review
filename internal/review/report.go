package review

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// JSON renders the report as indented, stable JSON.
func (r *Report) JSON() []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(r)
	return buf.Bytes()
}

func esc(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "`", "'")
}

// Markdown renders the report for humans.
func (r *Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# agent-injection-review report\n\n")
	s := r.Summary
	fmt.Fprintf(&b, "Reviewed %d file(s). %d finding(s): critical %d, high %d, medium %d, low %d\n\n", len(r.Surfaces), s.Total, s.Critical, s.High, s.Medium, s.Low)
	b.WriteString("## Input surfaces\n\n| File | Kind | Lines | External paths | Untrusted mark |\n|---|---|---|---|---|\n")
	for _, sf := range r.Surfaces {
		ext := strings.Join(sf.ExternalRefs, ", ")
		if ext == "" {
			ext = "-"
		}
		mark := "no"
		if sf.UntrustedMark {
			mark = "yes"
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %s | %s |\n", sf.File, sf.Kind, sf.Lines, esc(ext), mark)
	}
	b.WriteString("\n## Findings\n\n")
	if s.Total == 0 {
		b.WriteString("No findings.\n")
		return b.String()
	}
	b.WriteString("| ID | Severity | Location | Evidence |\n|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| %s | %s | %s:%d | `%s` |\n", f.ID, f.Severity, f.File, f.Line, esc(f.Evidence))
	}
	b.WriteString("\n## Proposed rewrites\n\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "- %s %s:%d: %s\n", f.ID, f.File, f.Line, f.Rewrite)
	}
	b.WriteString("\nRewrites are proposals only; no file was modified.\n")
	return b.String()
}
