package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Rule IDs organized across the three hygiene gates.
const (
	// Gate 1: Local-only & Privacy Zero-Leak
	RuleNoPersonalHub     = "no-personal-hub"
	RuleNoLocalAbsPath    = "no-local-abs-path"
	RuleNoPrivateIP       = "no-private-ip"
	RuleNoPrivateSkillRef = "no-private-skill-ref"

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

	// Gate 2 patterns
	rePSVarInvoke        = regexp.MustCompile(`&\s*\$(?:[A-Z][A-Z0-9_]{1,})\b`)
	rePSVarInvokeKnown   = regexp.MustCompile(`(?i)&\s*\$(?:EXE|WAKE|WM|CLI|BIN|TOOL|ACTFLOW|VISIO|ENDNOTE|MATHTYPE|RCCTL)\b`)
	reSkillDirLookup     = regexp.MustCompile(`(?i)(?:\$HOME|\$\{HOME\}|~|\$env:USERPROFILE|%USERPROFILE%)[\\/]+(?:\.claude[\\/]+skills|\.gemini[\\/]+config[\\/]+skills|\.agents-hub[\\/]+skills)(?:[\\/]|$|\b)`) // skill-lint:allow:no-personal-hub,no-hardcoded-engine-dir
	reHardcodedEngineDir = regexp.MustCompile(`(?i)(?:^|[\s"'` + "`" + `/\\(,])(\.(?:claude|gemini|agents-hub))(?:$|[\s"'` + "`" + `/\\),;:])`) // skill-lint:allow:no-personal-hub,no-hardcoded-engine-dir
	reLegacyCrossPython  = regexp.MustCompile(`(?i)\b(?:tex_to_mathtype|svg_to_vsd|convert_to_vsd|build_thesis|compile_thesis)\.py\b`) // skill-lint:allow:no-cross-skill-python
	reCrossFolderPython  = regexp.MustCompile(`(?i)(?:\.\.[\\/]+|skills[\\/]+[^\\/\s"'` + "`" + `]+[\\/]+scripts[\\/]+)[^\s"'` + "`" + `]*\.py\b`)

	// Gate 3 patterns
	reMermaidFence = regexp.MustCompile("(?i)^\\s*(?:`{3,}|~{3,})\\s*mermaid(?:\\s|$)")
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

// scanTextFile runs all line-based and document-level rules for a single text file.
func scanTextFile(relPath string, content string, cfg *Config, terms []termMatcher) []Finding {
	var findings []Finding
	content = strings.TrimPrefix(content, "\uFEFF")
	content = strings.ReplaceAll(content, "\r\n", "\n")

	base := path.Base(relPath)
	ext := strings.ToLower(path.Ext(relPath))
	isSkillMD := strings.EqualFold(base, "SKILL.md")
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

	// Gate 3: skill-frontmatter (SKILL.md only)
	if isSkillMD && !cfg.isRuleAllowed(RuleSkillFrontmatter, relPath) {
		findings = append(findings, checkSkillFrontmatter(relPath, lines)...)
	}

	return findings
}

// checkSkillFrontmatter verifies that SKILL.md starts with a valid YAML
// frontmatter block containing non-empty "name" and "description" fields.
func checkSkillFrontmatter(relPath string, lines []string) []Finding {
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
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
	if strings.TrimSpace(fields["name"]) == "" {
		findings = append(findings, Finding{
			Gate:     3,
			Rule:     RuleSkillFrontmatter,
			Severity: SeverityError,
			File:     relPath,
			Line:     1,
			Message:  "SKILL.md YAML frontmatter must define a non-empty \"name\" field",
		})
	}
	if strings.TrimSpace(fields["description"]) == "" {
		findings = append(findings, Finding{
			Gate:     3,
			Rule:     RuleSkillFrontmatter,
			Severity: SeverityError,
			File:     relPath,
			Line:     1,
			Message:  "SKILL.md YAML frontmatter must define a non-empty \"description\" field",
		})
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
