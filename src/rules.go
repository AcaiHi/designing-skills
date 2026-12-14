package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Rule IDs organized across the four hygiene gates.
const (
	// Gate 1: Local-only & Privacy Zero-Leak
	RuleNoPersonalHub     = "no-personal-hub"
	RuleNoLocalAbsPath    = "no-local-abs-path"
	RuleNoPrivateIP       = "no-private-ip"
	RuleNoPrivateSkillRef = "no-private-skill-ref"
	RuleNoPIIEmail        = "no-pii-email"
	RuleNoPIIPhone        = "no-pii-phone"

	// Gate 2: Cross-Platform PATH Contract
	RuleNoPathBoilerplate    = "no-path-boilerplate"
	RuleNoHardcodedEngineDir = "no-hardcoded-engine-dir"
	RuleNoCrossSkillPython   = "no-cross-skill-python"

	// Gate 3: Portfolio Quality Red Lines
	RuleNoEmoji           = "no-emoji"
	RuleNoMermaid         = "no-mermaid"
	RuleNoCoAuthoredBy    = "no-co-authored-by"
	RuleNoTrackedBinaries = "no-tracked-binaries"
	RuleSkillFrontmatter  = "skill-frontmatter"
	RuleOSSSkillDocs      = "oss-skill-docs"

	// Gate 4: Skill Structure
	RuleSkillStructureLimits = "skill-structure-limits"
	RuleSkillLinks           = "skill-links"
)

var defaultBannedTerms = []string{
	"using-server",     // skill-lint:allow:no-private-skill-ref
	"reviewing-thesis", // skill-lint:allow:no-private-skill-ref
	"wuthesis",         // skill-lint:allow:no-private-skill-ref
	"aco-nsp",          // skill-lint:allow:no-private-skill-ref
	"SELAB",            // skill-lint:allow:no-private-skill-ref
	"tangyuan",         // skill-lint:allow:no-private-skill-ref
}

var ossSkillRequiredFiles = []string{
	"README.md",
	"README.en.md",
	"CHANGELOG.md",
	"LICENSE",
	"docs/diagrams/architecture-zh.png",
	"docs/diagrams/architecture-en.png",
}

var (
	reInlineAllow = regexp.MustCompile(`skill-lint:allow(?::([a-z0-9,_-]+))?`)

	// Gate 1 patterns
	rePersonalHub     = regexp.MustCompile(`(?i)\.agents-hub\b`) // skill-lint:allow:no-personal-hub,no-hardcoded-engine-dir
	reWinUsersPath    = regexp.MustCompile(`(?i)(?:^|[^a-z0-9_])([a-z]:[\\/]+Users[\\/]+)([^\\/\s"'` + "`" + `|),;}\]]+)`)
	reMacUsersPath    = regexp.MustCompile(`(?:^|[\s"'` + "`" + `(=:,;\[{])(/Users/)([^/\s"'` + "`" + `|),;}\]]+)`)
	reWSLUsersPath    = regexp.MustCompile(`(?i)(?:^|[\s"'` + "`" + `(=:,;\[{])(/mnt/[a-z]/Users/)([^/\s"'` + "`" + `|),;}\]]+)`)
	rePersonalDrive   = regexp.MustCompile(`(?i)(?:^|[^a-z0-9_])(D:[\\/]+(?:Project|SELAB|work|Downloads)(?:[\\/]|$|\b))`) // skill-lint:allow:no-private-skill-ref
	reIPv4            = regexp.MustCompile(`(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})`)

	// Gate 1 PII patterns (--pii)
	rePIIEmail        = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	rePhoneTWMobile   = regexp.MustCompile(`(?:^|[^\dA-Za-z])(09\d{2}[-\s]?\d{3}[-\s]?\d{3})(?:$|[^\dA-Za-z])`)
	rePhoneTWLandline = regexp.MustCompile(`(?:^|[^\dA-Za-z])(0[2-8][-\s]?\d{3,4}[-\s]?\d{4})(?:$|[^\dA-Za-z])`)
	rePhoneIntl       = regexp.MustCompile(`(?:^|[^\dA-Za-z])(\+\d{1,3}[-\s]?\d{1,4}[-\s]?\d{3,4}[-\s]?\d{3,4})(?:$|[^\dA-Za-z])`)

	// Gate 2 patterns
	rePSVarInvoke        = regexp.MustCompile(`&\s*\$(?:[A-Z][A-Z0-9_]{1,})\b`)
	rePSVarInvokeKnown   = regexp.MustCompile(`(?i)&\s*\$(?:EXE|WAKE|WM|CLI|BIN|TOOL|ACTFLOW|VISIO|ENDNOTE|MATHTYPE|RCCTL)\b`)
	reSkillDirLookup     = regexp.MustCompile(`(?i)(?:\$HOME|\$\{HOME\}|~|\$env:USERPROFILE|%USERPROFILE%)[\\/]+(?:\.claude[\\/]+skills|\.gemini[\\/]+config[\\/]+skills|\.agents-hub[\\/]+skills)(?:[\\/]|$|\b)`) // skill-lint:allow:no-personal-hub,no-hardcoded-engine-dir
	reHardcodedEngineDir = regexp.MustCompile(`(?i)(?:^|[\s"'` + "`" + `/\\(,])(\.(?:claude|gemini|agents-hub))(?:$|[\s"'` + "`" + `/\\),;:])`) // skill-lint:allow:no-personal-hub,no-hardcoded-engine-dir
	reLegacyCrossPython  = regexp.MustCompile(`(?i)\b(?:tex_to_mathtype|svg_to_vsd|convert_to_vsd|build_thesis|compile_thesis)\.py\b`) // skill-lint:allow:no-cross-skill-python
	reCrossFolderPython  = regexp.MustCompile(`(?i)(?:\.\.[\\/]+|skills[\\/]+[^\\/\s"'` + "`" + `]+[\\/]+scripts[\\/]+)[^\s"'` + "`" + `]*\.py\b`)

	// Gate 3 patterns
	reMermaidFence = regexp.MustCompile("(?i)^\\s*(?:`{3,}|~{3,})\\s*mermaid(?:\\s|$)")

	// Gate 4 patterns
	reSkillName = regexp.MustCompile(`^[a-z0-9-]+$`)
	reXMLTag    = regexp.MustCompile(`<[A-Za-z/][^>]*>`)
)

type termMatcher struct {
	term string
	re   *regexp.Regexp
}

func compileTermMatchers(extra []string) []termMatcher {
	seen := make(map[string]bool)
	var list []termMatcher
	add := func(term string) {
		t := strings.TrimSpace(term)
		if t == "" {
			return
		}
		key := strings.ToLower(t)
		if seen[key] {
			return
		}
		seen[key] = true
		pat := `(?i)(?:^|[^a-z0-9_])` + regexp.QuoteMeta(t) + `(?:$|[^a-z0-9_])`
		list = append(list, termMatcher{
			term: t,
			re:   regexp.MustCompile(pat),
		})
	}
	for _, t := range defaultBannedTerms {
		add(t)
	}
	for _, t := range extra {
		add(t)
	}
	return list
}

type inlineAllow struct {
	all   bool
	rules map[string]bool
}

func parseInlineAllow(line string) inlineAllow {
	if !strings.Contains(line, "skill-lint:allow") {
		return inlineAllow{}
	}
	var res inlineAllow
	matches := reInlineAllow.FindAllStringSubmatch(line, -1)
	for _, m := range matches {
		if len(m) < 2 || m[1] == "" {
			res.all = true
			return res
		}
		if res.rules == nil {
			res.rules = make(map[string]bool)
		}
		for _, id := range strings.Split(m[1], ",") {
			id = strings.ToLower(strings.TrimSpace(id))
			if id != "" {
				res.rules[id] = true
			}
		}
	}
	return res
}

func (a inlineAllow) allows(ruleID string) bool {
	if a.all {
		return true
	}
	return a.rules[strings.ToLower(ruleID)]
}

func isPlaceholderUser(u string) bool {
	s := strings.TrimSpace(strings.ToLower(u))
	if s == "" {
		return true
	}
	// Angle brackets, env vars, or brace placeholders
	if (strings.HasPrefix(s, "<") && strings.HasSuffix(s, ">")) ||
		(strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")) ||
		(strings.HasPrefix(s, "%") && strings.HasSuffix(s, "%")) ||
		strings.HasPrefix(s, "$") {
		return true
	}
	switch s {
	case "user", "username", "your-name", "yourname", "your_name", "you", "name", "example", "alice", "bob":
		return true
	}
	return false
}

func detectLocalAbsPath(line string) (string, bool) {
	for _, m := range reWinUsersPath.FindAllStringSubmatch(line, -1) {
		if len(m) >= 3 && !isPlaceholderUser(m[2]) {
			return m[1] + m[2], true
		}
	}
	for _, m := range reMacUsersPath.FindAllStringSubmatch(line, -1) {
		if len(m) >= 3 && !isPlaceholderUser(m[2]) {
			return m[1] + m[2], true
		}
	}
	for _, m := range reWSLUsersPath.FindAllStringSubmatch(line, -1) {
		if len(m) >= 3 && !isPlaceholderUser(m[2]) {
			return m[1] + m[2], true
		}
	}
	if m := rePersonalDrive.FindStringSubmatch(line); len(m) >= 2 {
		return m[1], true
	}
	return "", false
}

func detectPrivateIP(line string) (string, bool) {
	locs := reIPv4.FindAllStringSubmatchIndex(line, -1)
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		if start > 0 {
			prev := line[start-1]
			if prev == '.' || prev == 'v' || prev == 'V' || (prev >= '0' && prev <= '9') {
				continue
			}
		}
		if end < len(line) {
			next := line[end]
			if next == '.' || (next >= '0' && next <= '9') {
				continue
			}
		}
		o1, err1 := strconv.Atoi(line[loc[2]:loc[3]])
		o2, err2 := strconv.Atoi(line[loc[4]:loc[5]])
		o3, err3 := strconv.Atoi(line[loc[6]:loc[7]])
		o4, err4 := strconv.Atoi(line[loc[8]:loc[9]])
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			continue
		}
		if o1 > 255 || o2 > 255 || o3 > 255 || o4 > 255 {
			continue
		}
		if isAllowedIP(o1, o2, o3, o4) {
			continue
		}
		if isBannedPrivateIP(o1, o2) {
			return line[start:end], true
		}
	}
	return "", false
}

func isAllowedIP(o1, o2, o3, o4 int) bool {
	if o1 == 127 && o2 == 0 && o3 == 0 && o4 == 1 {
		return true
	}
	if o1 == 0 && o2 == 0 && o3 == 0 && o4 == 0 {
		return true
	}
	// RFC 5737 TEST-NET-1 / TEST-NET-2 / TEST-NET-3 documentation ranges
	if (o1 == 192 && o2 == 0 && o3 == 2) ||
		(o1 == 198 && o2 == 51 && o3 == 100) ||
		(o1 == 203 && o2 == 0 && o3 == 113) {
		return true
	}
	return false
}

func isBannedPrivateIP(o1, o2 int) bool {
	// Tailscale / CGNAT: RFC 6598 (100.64.x.x - 100.127.x.x)
	if o1 == 100 && o2 >= 64 && o2 <= 127 {
		return true
	}
	// Institutional subnet: 163.18.x.x
	if o1 == 163 && o2 == 18 {
		return true
	}
	// RFC 1918: 192.168.x.x
	if o1 == 192 && o2 == 168 {
		return true
	}
	// RFC 1918: 10.x.x.x
	if o1 == 10 {
		return true
	}
	return false
}

// isEmojiRune precisely detects Unicode Emoji code points without triggering
// false positives on CJK characters, box drawing, arrows, or mathematical symbols.
func isEmojiRune(r rune) bool {
	switch {
	case r >= 0x1F300 && r <= 0x1F5FF: // Misc Symbols and Pictographs
		return true
	case r >= 0x1F600 && r <= 0x1F64F: // Emoticons
		return true
	case r >= 0x1F680 && r <= 0x1F6FF: // Transport & Map Symbols
		return true
	case r >= 0x1F7E0 && r <= 0x1F7EB: // Geometric Shapes Extended (Emoji circles/squares)
		return true
	case r >= 0x1F900 && r <= 0x1F9FF: // Supplemental Symbols and Pictographs
		return true
	case r >= 0x1FA70 && r <= 0x1FAFF: // Symbols and Pictographs Extended-A
		return true
	case r >= 0x1F1E6 && r <= 0x1F1FF: // Regional Indicator Symbols (flags)
		return true
	case r == 0xFE0F || r == 0x20E3: // Emoji Variation Selector-16 / Keycap
		return true
	case r == 0x231A || r == 0x231B:
		return true
	case r >= 0x23E9 && r <= 0x23F3:
		return true
	case r >= 0x23F8 && r <= 0x23FA:
		return true
	case (r >= 0x2600 && r <= 0x2604) || r == 0x2614 || r == 0x2615:
		return true
	case r >= 0x2648 && r <= 0x2653:
		return true
	case r == 0x267F || r == 0x2693 || r == 0x26A0 || r == 0x26A1:
		return true
	case r == 0x26AA || r == 0x26AB || r == 0x26BD || r == 0x26BE:
		return true
	case r == 0x26C4 || r == 0x26C5 || r == 0x26CE || r == 0x26D4:
		return true
	case r == 0x26EA || (r >= 0x26F2 && r <= 0x26F5) || r == 0x26FA || r == 0x26FD:
		return true
	case r == 0x2705 || (r >= 0x270A && r <= 0x270D) || r == 0x2728:
		return true
	case r == 0x274C || r == 0x274E || (r >= 0x2753 && r <= 0x2755) || r == 0x2757:
		return true
	case (r >= 0x2795 && r <= 0x2797) || r == 0x27B0 || r == 0x27BF:
		return true
	case r == 0x2B50 || r == 0x2B55:
		return true
	default:
		return false
	}
}

func findEmojiRune(s string) (rune, bool) {
	for _, r := range s {
		if isEmojiRune(r) {
			return r, true
		}
	}
	return 0, false
}

type scanOptions struct {
	pii      bool
	fileMode bool
}

// scanTextFile runs all line-based and document-level rules for a single text file.
func scanTextFile(relPath string, content string, cfg *Config, terms []termMatcher) []Finding {
	return scanTextFileWithOptions(relPath, content, cfg, terms, scanOptions{})
}

func scanTextFileWithOptions(relPath string, content string, cfg *Config, terms []termMatcher, opts scanOptions) []Finding {
	var findings []Finding
	content = strings.TrimPrefix(content, "\uFEFF")
	content = strings.ReplaceAll(content, "\r\n", "\n")

	base := path.Base(relPath)
	ext := strings.ToLower(path.Ext(relPath))
	isSkillMD := strings.EqualFold(base, "SKILL.md") && !isUnderTemplates(relPath)
	isMarkdown := ext == ".md" || ext == ".markdown"
	isNonTestGo := ext == ".go" && !strings.HasSuffix(strings.ToLower(base), "_test.go")

	lines := strings.Split(content, "\n")

	for idx, line := range lines {
		lineNum := idx + 1
		allow := parseInlineAllow(line)

		canEmit := func(ruleID string) bool {
			return !allow.allows(ruleID) && !cfg.isRuleAllowed(ruleID, relPath)
		}

		// Gate 1: no-personal-hub
		if canEmit(RuleNoPersonalHub) && rePersonalHub.MatchString(line) {
			findings = append(findings, Finding{
				Gate:     1,
				Rule:     RuleNoPersonalHub,
				Severity: SeverityError,
				File:     relPath,
				Line:     lineNum,
				Message:  "personal hub reference found; public repositories must not assume a personal central hub",
				Snippet:  truncateSnippet(line),
			})
		}

		// Gate 1: no-local-abs-path
		if canEmit(RuleNoLocalAbsPath) {
			if match, ok := detectLocalAbsPath(line); ok {
				findings = append(findings, Finding{
					Gate:     1,
					Rule:     RuleNoLocalAbsPath,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("local machine absolute path %q found; use relative paths or generic placeholders (<user>, /path/to/)", match),
					Snippet:  truncateSnippet(line),
				})
			}
		}

		// Gate 1: no-private-ip
		if canEmit(RuleNoPrivateIP) {
			if ip, ok := detectPrivateIP(line); ok {
				findings = append(findings, Finding{
					Gate:     1,
					Rule:     RuleNoPrivateIP,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("private or sensitive IP %q found; use 127.0.0.1, 0.0.0.0, or RFC 5737 test ranges", ip),
					Snippet:  truncateSnippet(line),
				})
			}
		}

		// Gate 1: no-private-skill-ref
		if canEmit(RuleNoPrivateSkillRef) {
			for _, tm := range terms {
				if tm.re.MatchString(line) {
					findings = append(findings, Finding{
						Gate:     1,
						Rule:     RuleNoPrivateSkillRef,
						Severity: SeverityError,
						File:     relPath,
						Line:     lineNum,
						Message:  fmt.Sprintf("private skill or internal term %q found in public repository", tm.term),
						Snippet:  truncateSnippet(line),
					})
					break
				}
			}
		}

		// Gate 1 (--pii): no-pii-email and no-pii-phone
		if opts.pii {
			if canEmit(RuleNoPIIEmail) {
				if email, ok := detectPIIEmail(line); ok {
					findings = append(findings, Finding{
						Gate:     1,
						Rule:     RuleNoPIIEmail,
						Severity: SeverityError,
						File:     relPath,
						Line:     lineNum,
						Message:  fmt.Sprintf("email address %q found; redact or replace with placeholder (@example.com)", email),
						Snippet:  truncateSnippet(line),
					})
				}
			}
			if canEmit(RuleNoPIIPhone) {
				if phone, ok := detectPIIPhone(line); ok {
					findings = append(findings, Finding{
						Gate:     1,
						Rule:     RuleNoPIIPhone,
						Severity: SeverityError,
						File:     relPath,
						Line:     lineNum,
						Message:  fmt.Sprintf("phone number %q found; redact before publishing", phone),
						Snippet:  truncateSnippet(line),
					})
				}
			}
		}

		// Gate 2: no-path-boilerplate (SKILL.md only)
		if isSkillMD && canEmit(RuleNoPathBoilerplate) {
			if m := rePSVarInvokeKnown.FindString(line); m != "" {
				findings = append(findings, Finding{
					Gate:     2,
					Rule:     RuleNoPathBoilerplate,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("PowerShell binary variable invocation %q found in SKILL.md; invoke CLI directly via PATH", m),
					Snippet:  truncateSnippet(line),
				})
			} else if m := rePSVarInvoke.FindString(line); m != "" {
				findings = append(findings, Finding{
					Gate:     2,
					Rule:     RuleNoPathBoilerplate,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("PowerShell variable invocation boilerplate %q found in SKILL.md; invoke CLI directly via PATH", m),
					Snippet:  truncateSnippet(line),
				})
			} else if m := reSkillDirLookup.FindString(line); m != "" {
				findings = append(findings, Finding{
					Gate:     2,
					Rule:     RuleNoPathBoilerplate,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("hardcoded skill install path %q found in SKILL.md; invoke CLI directly via PATH", m),
					Snippet:  truncateSnippet(line),
				})
			}
		}

		// Gate 2: no-hardcoded-engine-dir (non-test Go source only)
		if isNonTestGo && canEmit(RuleNoHardcodedEngineDir) {
			if m := reHardcodedEngineDir.FindStringSubmatch(line); len(m) >= 2 {
				findings = append(findings, Finding{
					Gate:     2,
					Rule:     RuleNoHardcodedEngineDir,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("hardcoded agent engine directory %q in Go source; resolve via PATH/config or explicitly annotate with skill-lint:allow:%s", m[1], RuleNoHardcodedEngineDir),
					Snippet:  truncateSnippet(line),
				})
			}
		}

		// Gate 2: no-cross-skill-python (non-test Go source only)
		if isNonTestGo && canEmit(RuleNoCrossSkillPython) {
			if m := reLegacyCrossPython.FindString(line); m != "" {
				findings = append(findings, Finding{
					Gate:     2,
					Rule:     RuleNoCrossSkillPython,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("legacy cross-skill Python script reference %q found in Go source; invoke standalone CLI via PATH instead", m),
					Snippet:  truncateSnippet(line),
				})
			} else if m := reCrossFolderPython.FindString(line); m != "" {
				findings = append(findings, Finding{
					Gate:     2,
					Rule:     RuleNoCrossSkillPython,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("cross-folder Python script path %q found in Go source; avoid hard coupling to another skill directory", m),
					Snippet:  truncateSnippet(line),
				})
			}
		}

		// Gate 3: no-emoji (all text files)
		if canEmit(RuleNoEmoji) {
			if r, ok := findEmojiRune(line); ok {
				findings = append(findings, Finding{
					Gate:     3,
					Rule:     RuleNoEmoji,
					Severity: SeverityError,
					File:     relPath,
					Line:     lineNum,
					Message:  fmt.Sprintf("emoji character U+%04X found; repository text files must remain emoji-free", r),
				})
			}
		}

		// Gate 3: no-mermaid (Markdown files)
		if isMarkdown && canEmit(RuleNoMermaid) && reMermaidFence.MatchString(line) {
			findings = append(findings, Finding{
				Gate:     3,
				Rule:     RuleNoMermaid,
				Severity: SeverityError,
				File:     relPath,
				Line:     lineNum,
				Message:  "Mermaid fenced code block found in Markdown; use pre-rendered vector SVG/PNG diagrams instead",
				Snippet:  truncateSnippet(line),
			})
		}
	}

	// Gate 3: skill-frontmatter & Gate 4: skill-structure-limits (SKILL.md only)
	if isSkillMD {
		checkFM := !cfg.isRuleAllowed(RuleSkillFrontmatter, relPath)
		checkLimits := !cfg.isRuleAllowed(RuleSkillStructureLimits, relPath)
		if checkFM || checkLimits {
			findings = append(findings, checkSkillFrontmatterAndLimits(relPath, lines, checkFM, checkLimits)...)
		}
	}

	return findings
}

// checkSkillFrontmatterAndLimits verifies Gate 3 frontmatter presence and Gate 4 structural limits.
func checkSkillFrontmatterAndLimits(relPath string, lines []string, checkFM, checkLimits bool) []Finding {
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		if !checkFM {
			return nil
		}
		return []Finding{{
			Gate:     3,
			Rule:     RuleSkillFrontmatter,
			Severity: SeverityError,
			File:     relPath,
			Line:     1,
			Message:  "SKILL.md must begin with YAML frontmatter delimited by '---'",
		}}
	}

	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx < 0 {
		if !checkFM {
			return nil
		}
		return []Finding{{
			Gate:     3,
			Rule:     RuleSkillFrontmatter,
			Severity: SeverityError,
			File:     relPath,
			Line:     1,
			Message:  "SKILL.md YAML frontmatter is not closed with '---'",
		}}
	}

	fields := parseFrontmatterFields(lines[1:endIdx])
	var findings []Finding
	name := strings.TrimSpace(fields["name"])
	desc := strings.TrimSpace(fields["description"])

	if checkFM {
		if name == "" {
			findings = append(findings, Finding{
				Gate:     3,
				Rule:     RuleSkillFrontmatter,
				Severity: SeverityError,
				File:     relPath,
				Line:     1,
				Message:  "SKILL.md YAML frontmatter must define a non-empty \"name\" field",
			})
		}
		if desc == "" {
			findings = append(findings, Finding{
				Gate:     3,
				Rule:     RuleSkillFrontmatter,
				Severity: SeverityError,
				File:     relPath,
				Line:     1,
				Message:  "SKILL.md YAML frontmatter must define a non-empty \"description\" field",
			})
		}
	}

	if checkLimits {
		bodyEnd := len(lines)
		if bodyEnd > endIdx+1 && lines[bodyEnd-1] == "" {
			bodyEnd--
		}
		bodyCount := bodyEnd - (endIdx + 1)
		if bodyCount >= 500 {
			findings = append(findings, Finding{
				Gate:     4,
				Rule:     RuleSkillStructureLimits,
				Severity: SeverityError,
				File:     relPath,
				Line:     endIdx + 1,
				Message:  fmt.Sprintf("SKILL.md body has %d lines (must be < 500); split details into reference/ files", bodyCount),
			})
		}
		if name != "" {
			if utf8.RuneCountInString(name) > 64 {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillStructureLimits,
					Severity: SeverityError,
					File:     relPath,
					Line:     1,
					Message:  fmt.Sprintf("SKILL.md name %q exceeds 64 characters (%d)", name, utf8.RuneCountInString(name)),
				})
			}
			if !reSkillName.MatchString(name) {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillStructureLimits,
					Severity: SeverityError,
					File:     relPath,
					Line:     1,
					Message:  fmt.Sprintf("SKILL.md name %q must match ^[a-z0-9-]+$", name),
				})
			}
			lowerName := strings.ToLower(name)
			if strings.Contains(lowerName, "anthropic") || strings.Contains(lowerName, "claude") {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillStructureLimits,
					Severity: SeverityError,
					File:     relPath,
					Line:     1,
					Message:  fmt.Sprintf("SKILL.md name %q must not contain reserved words (anthropic, claude)", name),
				})
			}
		}
		if desc != "" {
			if descLen := utf8.RuneCountInString(desc); descLen > 1024 {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillStructureLimits,
					Severity: SeverityError,
					File:     relPath,
					Line:     1,
					Message:  fmt.Sprintf("SKILL.md description exceeds 1024 characters (%d)", descLen),
				})
			}
			if reXMLTag.MatchString(desc) {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillStructureLimits,
					Severity: SeverityError,
					File:     relPath,
					Line:     1,
					Message:  "SKILL.md description must not contain XML/HTML tags",
				})
			}
		}
	}

	return findings
}

// parseFrontmatterFields extracts top-level scalar and block-scalar values
// from YAML frontmatter lines without external dependencies.
func parseFrontmatterFields(lines []string) map[string]string {
	fields := make(map[string]string)
	currentKey := ""
	inBlock := false
	var blockBuf []string

	flush := func() {
		if currentKey != "" && inBlock {
			fields[currentKey] = strings.TrimSpace(strings.Join(blockBuf, " "))
		}
		currentKey = ""
		inBlock = false
		blockBuf = nil
	}

	for _, raw := range lines {
		if inBlock {
			if strings.TrimSpace(raw) == "" {
				continue
			}
			if countLeadingSpaces(raw) > 0 {
				blockBuf = append(blockBuf, strings.TrimSpace(raw))
				continue
			}
			flush()
		}

		cleaned := stripYAMLComment(raw)
		trimmed := strings.TrimSpace(cleaned)
		if trimmed == "" || countLeadingSpaces(cleaned) > 0 {
			continue
		}
		colonIdx := strings.IndexByte(trimmed, ':')
		if colonIdx <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:colonIdx])
		val := strings.TrimSpace(trimmed[colonIdx+1:])
		if val == ">" || val == ">-" || val == ">+" || val == "|" || val == "|-" || val == "|+" {
			currentKey = key
			inBlock = true
			blockBuf = nil
			continue
		}
		fields[key] = unquoteYAML(val)
	}
	flush()
	return fields
}

// checkOSSSkillDocs enforces required portfolio documentation files for --profile oss-skill.
func checkOSSSkillDocs(root string, cfg *Config) []Finding {
	var findings []Finding
	for _, req := range ossSkillRequiredFiles {
		if cfg.isRuleAllowed(RuleOSSSkillDocs, req) || cfg.isPathIgnored(req) {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(req))
		info, err := os.Stat(full)
		if err != nil {
			findings = append(findings, Finding{
				Gate:     3,
				Rule:     RuleOSSSkillDocs,
				Severity: SeverityError,
				File:     req,
				Message:  fmt.Sprintf("required oss-skill deliverable %q is missing", req),
			})
			continue
		}
		if info.IsDir() || info.Size() == 0 {
			findings = append(findings, Finding{
				Gate:     3,
				Rule:     RuleOSSSkillDocs,
				Severity: SeverityError,
				File:     req,
				Message:  fmt.Sprintf("required oss-skill deliverable %q must be a non-empty file", req),
			})
		}
	}
	return findings
}

func truncateSnippet(s string) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) > 120 {
		return string(runes[:117]) + "..."
	}
	return s
}

func isUnderTemplates(relPath string) bool {
	norm := normalizeRelPath(relPath)
	return strings.HasPrefix(norm, "templates/") || strings.Contains(norm, "/templates/")
}

func isPortfolioRootDoc(relPath string) bool {
	switch normalizeRelPath(relPath) {
	case "README.md", "README.en.md", "CHANGELOG.md", "SKILL.md", "AGENTS.md":
		return true
	default:
		return false
	}
}

func detectPIIEmail(line string) (string, bool) {
	locs := rePIIEmail.FindAllStringIndex(line, -1)
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		addr := line[start:end]
		lower := strings.ToLower(addr)

		// Exempt SSH git remotes: git@<host>:<owner>/<repo>.git or ssh://git@...
		if strings.HasPrefix(lower, "git@") {
			if end < len(line) && line[end] == ':' {
				continue
			}
			if strings.HasSuffix(strings.ToLower(line[:start]), "ssh://") {
				continue
			}
		}

		atIdx := strings.IndexByte(lower, '@')
		if atIdx <= 0 {
			continue
		}
		domain := lower[atIdx+1:]
		if domain == "example.com" || strings.HasSuffix(domain, ".example.com") ||
			domain == "example.org" || strings.HasSuffix(domain, ".example.org") ||
			domain == "example.net" || strings.HasSuffix(domain, ".example.net") ||
			domain == "localhost" || strings.HasSuffix(domain, ".localhost") ||
			domain == "noreply.github.com" || strings.HasSuffix(domain, ".noreply.github.com") {
			continue
		}
		return addr, true
	}
	return "", false
}

func detectPIIPhone(line string) (string, bool) {
	if m := rePhoneTWMobile.FindStringSubmatch(line); len(m) >= 2 {
		return m[1], true
	}
	if m := rePhoneTWLandline.FindStringSubmatch(line); len(m) >= 2 {
		return m[1], true
	}
	if m := rePhoneIntl.FindStringSubmatch(line); len(m) >= 2 {
		return m[1], true
	}
	return "", false
}

// checkSkillLinks enforces Gate 4 relative link integrity and 1-level reference structure
// whenever SKILL.md exists at the repository/skill root.
func checkSkillLinks(root string, cfg *Config) []Finding {
	skillPath := filepath.Join(root, "SKILL.md")
	info, err := os.Stat(skillPath)
	if err != nil || info.IsDir() {
		return nil
	}
	if cfg.isPathIgnored("SKILL.md") || cfg.isRuleAllowed(RuleSkillLinks, "SKILL.md") {
		return nil
	}

	data, err := os.ReadFile(skillPath)
	if err != nil {
		return nil
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		absRoot = root
	}

	var findings []Finding
	firstLevelDocs := make(map[string]bool)

	content := strings.TrimPrefix(string(data), "\uFEFF")
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")

	var fenceChar byte
	var fenceLen int
	for idx, line := range lines {
		lineNum := idx + 1
		if toggled, fc, fl := updateFenceState(line, fenceChar, fenceLen); toggled {
			fenceChar, fenceLen = fc, fl
			continue
		}
		if fenceChar != 0 {
			continue
		}
		allow := parseInlineAllow(line)
		if allow.allows(RuleSkillLinks) {
			continue
		}

		for _, target := range extractMarkdownLinkTargets(line) {
			if strings.Contains(target, "\\") {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillLinks,
					Severity: SeverityError,
					File:     "SKILL.md",
					Line:     lineNum,
					Message:  fmt.Sprintf("relative link %q must use forward slashes ('/') instead of backslashes", target),
					Snippet:  truncateSnippet(line),
				})
				continue
			}

			resolved := filepath.Clean(filepath.Join(absRoot, filepath.FromSlash(target)))
			relToRoot, relErr := filepath.Rel(absRoot, resolved)
			if relErr != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillLinks,
					Severity: SeverityError,
					File:     "SKILL.md",
					Line:     lineNum,
					Message:  fmt.Sprintf("relative link %q escapes skill root directory", target),
					Snippet:  truncateSnippet(line),
				})
				continue
			}

			st, statErr := os.Stat(resolved)
			if statErr != nil {
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillLinks,
					Severity: SeverityError,
					File:     "SKILL.md",
					Line:     lineNum,
					Message:  fmt.Sprintf("broken relative link %q in SKILL.md: target does not exist", target),
					Snippet:  truncateSnippet(line),
				})
				continue
			}

			if !st.IsDir() {
				normTarget := normalizeRelPath(relToRoot)
				ext := strings.ToLower(path.Ext(normTarget))
				if ext == ".md" || ext == ".markdown" {
					firstLevelDocs[normTarget] = true
				}
			}
		}
	}

	// Check 1-level reference constraint for non-root .md files linked from SKILL.md.
	sortedFirst := make([]string, 0, len(firstLevelDocs))
	for doc := range firstLevelDocs {
		sortedFirst = append(sortedFirst, doc)
	}
	sort.Strings(sortedFirst)

	for _, docRel := range sortedFirst {
		if isPortfolioRootDoc(docRel) || isUnderTemplates(docRel) {
			continue
		}
		if cfg.isPathIgnored(docRel) || cfg.isRuleAllowed(RuleSkillLinks, docRel) {
			continue
		}

		docFull := filepath.Join(absRoot, filepath.FromSlash(docRel))
		docData, readErr := os.ReadFile(docFull)
		if readErr != nil {
			continue
		}
		docText := strings.TrimPrefix(string(docData), "\uFEFF")
		docText = strings.ReplaceAll(docText, "\r\n", "\n")
		docLines := strings.Split(docText, "\n")
		docDir := filepath.Dir(docFull)

		var dFenceChar byte
		var dFenceLen int
		for idx, line := range docLines {
			lineNum := idx + 1
			if toggled, fc, fl := updateFenceState(line, dFenceChar, dFenceLen); toggled {
				dFenceChar, dFenceLen = fc, fl
				continue
			}
			if dFenceChar != 0 {
				continue
			}
			allow := parseInlineAllow(line)
			if allow.allows(RuleSkillLinks) {
				continue
			}

			for _, target := range extractMarkdownLinkTargets(line) {
				if strings.Contains(target, "\\") {
					findings = append(findings, Finding{
						Gate:     4,
						Rule:     RuleSkillLinks,
						Severity: SeverityError,
						File:     docRel,
						Line:     lineNum,
						Message:  fmt.Sprintf("relative link %q must use forward slashes ('/') instead of backslashes", target),
						Snippet:  truncateSnippet(line),
					})
					continue
				}

				resolved := filepath.Clean(filepath.Join(docDir, filepath.FromSlash(target)))
				relToRoot, relErr := filepath.Rel(absRoot, resolved)
				if relErr != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
					continue
				}
				normTarget := normalizeRelPath(relToRoot)
				ext := strings.ToLower(path.Ext(normTarget))
				if ext != ".md" && ext != ".markdown" {
					continue
				}
				if isPortfolioRootDoc(normTarget) || isUnderTemplates(normTarget) || firstLevelDocs[normTarget] {
					continue
				}
				findings = append(findings, Finding{
					Gate:     4,
					Rule:     RuleSkillLinks,
					Severity: SeverityError,
					File:     docRel,
					Line:     lineNum,
					Message:  fmt.Sprintf("nested reference %q in %s; link reference files directly from SKILL.md (1-level depth)", target, docRel),
					Snippet:  truncateSnippet(line),
				})
			}
		}
	}

	return findings
}

func updateFenceState(line string, curChar byte, curLen int) (bool, byte, int) {
	trimmed := strings.TrimLeft(line, " \t")
	if len(trimmed) < 3 {
		return false, curChar, curLen
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return false, curChar, curLen
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return false, curChar, curLen
	}
	if curChar == 0 {
		// Opening fence: backtick info string cannot contain backticks.
		if ch == '`' && strings.ContainsRune(trimmed[n:], '`') {
			return false, curChar, curLen
		}
		return true, ch, n
	}
	if ch == curChar && n >= curLen && strings.TrimSpace(trimmed[n:]) == "" {
		return true, 0, 0
	}
	return false, curChar, curLen
}

func stripInlineCodeSpans(line string) string {
	if !strings.ContainsRune(line, '`') {
		return line
	}
	var b strings.Builder
	b.Grow(len(line))
	i := 0
	for i < len(line) {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		tickLen := 0
		for i+tickLen < len(line) && line[i+tickLen] == '`' {
			tickLen++
		}
		// Find matching closing backtick run of exact same length.
		closePos := -1
		j := i + tickLen
		for j < len(line) {
			if line[j] == '`' {
				run := 0
				for j+run < len(line) && line[j+run] == '`' {
					run++
				}
				if run == tickLen {
					closePos = j
					break
				}
				j += run
				continue
			}
			j++
		}
		if closePos >= 0 {
			for k := i; k < closePos+tickLen; k++ {
				b.WriteByte(' ')
			}
			i = closePos + tickLen
		} else {
			b.WriteString(line[i : i+tickLen])
			i += tickLen
		}
	}
	return b.String()
}

func extractMarkdownLinkTargets(line string) []string {
	if !strings.Contains(line, "](") {
		return nil
	}
	cleaned := stripInlineCodeSpans(line)
	var targets []string
	pos := 0
	for pos < len(cleaned) {
		idx := strings.Index(cleaned[pos:], "](")
		if idx < 0 {
			break
		}
		start := pos + idx + 2
		depth := 1
		end := -1
		for i := start; i < len(cleaned); i++ {
			switch cleaned[i] {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					end = i
				}
			}
			if end >= 0 {
				break
			}
		}
		if end < 0 {
			break
		}
		raw := strings.TrimSpace(cleaned[start:end])
		pos = end + 1

		if raw == "" {
			continue
		}
		var target string
		if strings.HasPrefix(raw, "<") {
			if gt := strings.IndexByte(raw[1:], '>'); gt >= 0 {
				target = strings.TrimSpace(raw[1 : 1+gt])
			} else {
				target = raw
			}
		} else {
			fields := strings.Fields(raw)
			if len(fields) > 0 {
				target = fields[0]
			}
		}
		if target == "" || strings.HasPrefix(target, "#") {
			continue
		}
		lower := strings.ToLower(target)
		if strings.HasPrefix(lower, "http://") ||
			strings.HasPrefix(lower, "https://") ||
			strings.HasPrefix(lower, "mailto:") ||
			strings.HasPrefix(lower, "tel:") ||
			strings.HasPrefix(lower, "data:") {
			continue
		}
		if hashIdx := strings.IndexByte(target, '#'); hashIdx >= 0 {
			target = target[:hashIdx]
		}
		if target != "" {
			targets = append(targets, target)
		}
	}
	return targets
}
