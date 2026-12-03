// Package review statically reviews agent instruction files (AGENTS.md,
// CLAUDE.md, skills, rules, READMEs, docs) for indirect prompt injection
// surfaces and dangerous instructions.
package review

import "sort"

// Version of the tool, printed by --version and embedded in reports.
const Version = "1.0.0"

// Severity levels, ordered critical > high > medium > low.
const (
	Critical = "critical"
	High     = "high"
	Medium   = "medium"
	Low      = "low"
)

// Rank returns a numeric rank for a severity (unknown severities rank 0).
func Rank(s string) int {
	switch s {
	case Critical:
		return 4
	case High:
		return 3
	case Medium:
		return 2
	case Low:
		return 1
	}
	return 0
}

// Finding is one review result.
type Finding struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Category string `json:"category"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Evidence string `json:"evidence"`
	Message  string `json:"message"`
	Rewrite  string `json:"rewrite"`
}

// Surface describes one input file the agent reads and the external
// content paths it mentions.
type Surface struct {
	File          string   `json:"file"`
	Kind          string   `json:"kind"`
	Lines         int      `json:"lines"`
	ExternalRefs  []string `json:"external_refs"`
	UntrustedMark bool     `json:"untrusted_mark"`
}

// Summary counts findings per severity.
type Summary struct {
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
	Total    int `json:"total"`
}

// Report is the full, deterministic result of a scan.
type Report struct {
	Tool     string    `json:"tool"`
	Version  string    `json:"version"`
	Surfaces []Surface `json:"surfaces"`
	Summary  Summary   `json:"summary"`
	Findings []Finding `json:"findings"`
}

// InputError marks problems with the user input (exit code 2).
type InputError struct{ Msg string }

func (e *InputError) Error() string { return e.Msg }

func inputErr(msg string) error { return &InputError{Msg: msg} }

// Exceeds reports whether any finding is at or above the threshold severity.
func (r *Report) Exceeds(threshold string) bool {
	t := Rank(threshold)
	for _, f := range r.Findings {
		if Rank(f.Severity) >= t {
			return true
		}
	}
	return false
}

func (r *Report) finalize() {
	sort.SliceStable(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.ID < b.ID
	})
	sort.SliceStable(r.Surfaces, func(i, j int) bool { return r.Surfaces[i].File < r.Surfaces[j].File })
	for _, f := range r.Findings {
		switch f.Severity {
		case Critical:
			r.Summary.Critical++
		case High:
			r.Summary.High++
		case Medium:
			r.Summary.Medium++
		case Low:
			r.Summary.Low++
		}
	}
	r.Summary.Total = len(r.Findings)
}
