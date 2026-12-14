package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// Severity classifies a lint finding.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Finding describes a single rule violation detected by skill-lint.
type Finding struct {
	Gate     int      `json:"gate"`
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
	Snippet  string   `json:"snippet,omitempty"`
}

// Report aggregates all findings and execution statistics for a check run.
type Report struct {
	Version      string    `json:"version"`
	Profile      string    `json:"profile"`
	Root         string    `json:"root"`
	FilesScanned int       `json:"files_scanned"`
	DurationMs   int64     `json:"duration_ms"`
	Errors       int       `json:"errors"`
	Warnings     int       `json:"warnings"`
	Passed       bool      `json:"passed"`
	Findings     []Finding `json:"findings"`
}

// finalize sorts findings deterministically and computes summary counts.
func (r *Report) finalize(strict bool, elapsed time.Duration) {
	r.DurationMs = elapsed.Milliseconds()
	sort.Slice(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Gate != b.Gate {
			return a.Gate < b.Gate
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})

	errs, warns := 0, 0
	for i := range r.Findings {
		if strict && r.Findings[i].Severity == SeverityWarning {
			r.Findings[i].Severity = SeverityError
		}
		if r.Findings[i].Severity == SeverityError {
			errs++
		} else {
			warns++
		}
	}
	r.Errors = errs
	r.Warnings = warns
	r.Passed = errs == 0
}

// writeJSON encodes the report as indented JSON.
func (r *Report) writeJSON(w io.Writer) error {
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// writeText formats a clean human-readable report and optional GitHub Actions annotations.
func (r *Report) writeText(w io.Writer, githubAnnotations bool) {
	fmt.Fprintf(w, "skill-lint %s (profile: %s) scanned %d file(s) in %dms\n",
		r.Version, r.Profile, r.FilesScanned, r.DurationMs)

	for _, f := range r.Findings {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		level := strings.ToUpper(string(f.Severity))
		fmt.Fprintf(w, "  %s [G%d/%s] %s - %s\n", level, f.Gate, f.Rule, loc, f.Message)
		if githubAnnotations {
			writeGitHubAnnotation(w, f)
		}
	}

	status := "PASS"
	if !r.Passed {
		status = "FAIL"
	}
	fmt.Fprintf(w, "Summary: %d error(s), %d warning(s) - %s\n", r.Errors, r.Warnings, status)
}

func writeGitHubAnnotation(w io.Writer, f Finding) {
	cmd := "error"
	if f.Severity == SeverityWarning {
		cmd = "warning"
	}
	var props []string
	if f.File != "" {
		props = append(props, "file="+escapeAnnotationProp(f.File))
	}
	if f.Line > 0 {
		props = append(props, fmt.Sprintf("line=%d", f.Line))
	}
	props = append(props, "title="+escapeAnnotationProp(fmt.Sprintf("skill-lint [%s]", f.Rule)))
	fmt.Fprintf(w, "::%s %s::%s\n", cmd, strings.Join(props, ","), escapeAnnotationMsg(f.Message))
}

func escapeAnnotationProp(s string) string {
	s = strings.ReplaceAll(s, "%", "%25")
	s = strings.ReplaceAll(s, "\r", "%0D")
	s = strings.ReplaceAll(s, "\n", "%0A")
	s = strings.ReplaceAll(s, ":", "%3A")
	s = strings.ReplaceAll(s, ",", "%2C")
	return s
}

func escapeAnnotationMsg(s string) string {
	s = strings.ReplaceAll(s, "%", "%25")
	s = strings.ReplaceAll(s, "\r", "%0D")
	s = strings.ReplaceAll(s, "\n", "%0A")
	return s
}
