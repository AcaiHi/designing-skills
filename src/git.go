package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reCoAuthoredBy = regexp.MustCompile(`(?im)^\s*co-authored-by\s*:`)
	reAIGenerated  = regexp.MustCompile(`(?i)\bgenerated\s+(?:with|by)\s+(?:claude|chatgpt|copilot|gemini|antigravity|openai|codex|ai)\b`)
	reAIAssistedBy = regexp.MustCompile(`(?im)^\s*(?:assisted-by|signed-off-by)\s*:.*(?:claude|anthropic|copilot|openai|gemini|noreply@anthropic\.com)`)
)

var forbiddenBinaryExts = map[string]bool{
	".exe":   true,
	".dll":   true,
	".so":    true,
	".dylib": true,
	".pyc":   true,
}

func isGitRepo(root string) bool {
	if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
		return true
	}
	cmd := exec.Command("git", "-C", root, "rev-parse", "--is-inside-work-tree")
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// checkGitLog scans git commit messages for Co-Authored-By or AI attribution tags.
func checkGitLog(root string, cfg *Config, explicit bool) []Finding {
	if cfg.isRuleAllowed(RuleNoCoAuthoredBy, ".git/log") {
		return nil
	}
	if !isGitRepo(root) {
		if explicit {
			return []Finding{{
				Gate:     3,
				Rule:     RuleNoCoAuthoredBy,
				Severity: SeverityWarning,
				File:     ".git/log",
				Message:  "--git-log requested but target directory is not a git repository; skipped commit history check",
			}}
		}
		return nil
	}

	cmd := exec.Command("git", "-C", root, "log", "--format=%H%x1f%s%x1f%b%x1e")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		// Empty git repo with no commits yet is valid.
		errText := strings.ToLower(stderr.String())
		if strings.Contains(errText, "does not have any commits yet") || strings.Contains(errText, "bad default revision") {
			return nil
		}
		return []Finding{{
			Gate:     3,
			Rule:     RuleNoCoAuthoredBy,
			Severity: SeverityWarning,
			File:     ".git/log",
			Message:  fmt.Sprintf("unable to inspect git log: %v", err),
		}}
	}

	var findings []Finding
	records := bytes.Split(out, []byte{0x1e})
	for _, rec := range records {
		rec = bytes.TrimSpace(rec)
		if len(rec) == 0 {
			continue
		}
		parts := bytes.SplitN(rec, []byte{0x1f}, 3)
		if len(parts) < 2 {
			continue
		}
		sha := string(parts[0])
		if len(sha) > 7 {
			sha = sha[:7]
		}
		subject := strings.TrimSpace(string(parts[1]))
		body := ""
		if len(parts) == 3 {
			body = string(parts[2])
		}
		fullMsg := subject + "\n" + body

		if reason, hit := detectForbiddenAttribution(fullMsg); hit {
			findings = append(findings, Finding{
				Gate:     3,
				Rule:     RuleNoCoAuthoredBy,
				Severity: SeverityError,
				File:     ".git/log",
				Message:  fmt.Sprintf("commit %s (%q) contains forbidden attribution marker (%s)", sha, truncateSnippet(subject), reason),
			})
		}
	}
	return findings
}

func detectForbiddenAttribution(msg string) (string, bool) {
	if reCoAuthoredBy.MatchString(msg) {
		return "Co-Authored-By", true
	}
	if reAIAssistedBy.MatchString(msg) {
		return "AI attribution trailer", true
	}
	if reAIGenerated.MatchString(msg) {
		return "AI generated-by marker", true
	}
	return "", false
}

// checkTrackedBinaries ensures no compiled binaries or Python bytecode are tracked
// in git (or present in a non-git directory outside .git and bin).
func checkTrackedBinaries(root string, cfg *Config) []Finding {
	if isGitRepo(root) {
		cmd := exec.Command("git", "-C", root, "ls-files", "-z")
		out, err := cmd.Output()
		if err == nil {
			var findings []Finding
			for _, raw := range bytes.Split(out, []byte{0}) {
				if len(raw) == 0 {
					continue
				}
				rel := normalizeRelPath(string(raw))
				if cfg.isPathIgnored(rel) || cfg.isRuleAllowed(RuleNoTrackedBinaries, rel) {
					continue
				}
				if reason, bad := isForbiddenBinaryPath(rel); bad {
					findings = append(findings, Finding{
						Gate:     3,
						Rule:     RuleNoTrackedBinaries,
						Severity: SeverityError,
						File:     rel,
						Message:  fmt.Sprintf("tracked binary artifact %q (%s) must not be committed to git", rel, reason),
					})
				}
			}
			return findings
		}
	}

	// Non-git fallback: walk working directory excluding .git and bin.
	var findings []Finding
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		relFS, err := filepath.Rel(root, p)
		if err != nil || relFS == "." {
			return nil
		}
		rel := normalizeRelPath(relFS)
		if strings.EqualFold(d.Name(), ".git") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if name == "bin" || name == "node_modules" || name == "vendor" {
				return filepath.SkipDir
			}
			if cfg.isPathIgnored(rel + "/") {
				return filepath.SkipDir
			}
			return nil
		}
		if cfg.isPathIgnored(rel) || cfg.isRuleAllowed(RuleNoTrackedBinaries, rel) {
			return nil
		}
		if reason, bad := isForbiddenBinaryPath(rel); bad {
			findings = append(findings, Finding{
				Gate:     3,
				Rule:     RuleNoTrackedBinaries,
				Severity: SeverityError,
				File:     rel,
				Message:  fmt.Sprintf("binary artifact %q (%s) should not be shipped in source tree", rel, reason),
			})
		}
		return nil
	})
	return findings
}

func isForbiddenBinaryPath(rel string) (string, bool) {
	lower := strings.ToLower(normalizeRelPath(rel))
	for _, seg := range strings.Split(lower, "/") {
		if seg == "__pycache__" {
			return "__pycache__", true
		}
	}
	ext := path.Ext(lower)
	if forbiddenBinaryExts[ext] {
		return ext, true
	}
	return "", false
}
