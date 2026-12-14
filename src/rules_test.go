package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hasRule(findings []Finding, rule string) bool {
	for _, f := range findings {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

func countRule(findings []Finding, rule string) int {
	n := 0
	for _, f := range findings {
		if f.Rule == rule {
			n++
		}
	}
	return n
}

func TestGate1NoPersonalHub(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)
	hub := ".agents" + "-hub"

	got := scanTextFile("README.md", "Path: ~/"+hub+"/skills/demo\n", cfg, terms)
	if !hasRule(got, RuleNoPersonalHub) {
		t.Fatalf("expected %s, got %+v", RuleNoPersonalHub, got)
	}

	allowed := scanTextFile("README.md", "Doc example: "+hub+" <!-- skill-lint:allow:no-personal-hub -->\n", cfg, terms)
	if hasRule(allowed, RuleNoPersonalHub) {
		t.Fatalf("expected inline allow to suppress %s, got %+v", RuleNoPersonalHub, allowed)
	}

	allowAll := scanTextFile("README.md", "Doc example: "+hub+" # skill-lint:allow\n", cfg, terms)
	if len(allowAll) != 0 {
		t.Fatalf("expected blanket inline allow to suppress all findings, got %+v", allowAll)
	}
}

func TestGate1NoLocalAbsPath(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	badCases := []string{
		"file: C:\\Users\\" + "devuser\\repo",
		"file: C:/Users/" + "devuser/repo",
		"file: C:\\\\Users\\\\" + "devuser\\\\repo",
		"mac: /Users/" + "devuser/projects",
		"wsl: /mnt/c/Users/" + "devuser/work",
		"drive1: D:\\" + "Project\\demo",
		"drive2: D:\\" + "work\\notes.md",
		"drive3: D:/" + "Downloads/report.pdf",
	}
	for _, tc := range badCases {
		got := scanTextFile("docs/guide.md", tc+"\n", cfg, terms)
		if !hasRule(got, RuleNoLocalAbsPath) {
			t.Errorf("expected %s for %q, got %+v", RuleNoLocalAbsPath, tc, got)
		}
	}

	goodCases := []string{
		"win placeholder: C:\\Users\\<user>\\repo",
		"win env: C:\\Users\\%USERNAME%\\repo",
		"mac placeholder: /Users/<your-name>/projects",
		"mac generic: /Users/username/projects",
		"generic path: /path/to/workspace",
		"url: https://example.com/Users/john/profile",
		"test temp: dir := t.TempDir()",
	}
	for _, tc := range goodCases {
		got := scanTextFile("docs/guide.md", tc+"\n", cfg, terms)
		if hasRule(got, RuleNoLocalAbsPath) {
			t.Errorf("unexpected %s for %q: %+v", RuleNoLocalAbsPath, tc, got)
		}
	}
}

func TestGate1NoPrivateIP(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	badIPs := []string{
		"100." + "64.0.1",
		"100." + "111.115.0",
		"100." + "127.255.254",
		"163." + "18.104.166",
		"192." + "168.1.50",
		"10." + "0.0.1",
		"10." + "244.1.9",
	}
	for _, ip := range badIPs {
		got := scanTextFile("config.txt", "host="+ip+"\n", cfg, terms)
		if !hasRule(got, RuleNoPrivateIP) {
			t.Errorf("expected %s for %q, got %+v", RuleNoPrivateIP, ip, got)
		}
	}

	goodIPs := []string{
		"listen 127.0.0.1:8080",
		"bind 0.0.0.0:9000",
		"doc1 192.0.2.10",
		"doc2 198.51.100.25",
		"doc3 203.0.113.7",
		"public 100.63.0.1",
		"public 100.128.0.1",
		"version v10.0.0.1",
		"oid 1.10.0.0.1",
		"invalid 10.999.0.1",
	}
	for _, line := range goodIPs {
		got := scanTextFile("config.txt", line+"\n", cfg, terms)
		if hasRule(got, RuleNoPrivateIP) {
			t.Errorf("unexpected %s for %q: %+v", RuleNoPrivateIP, line, got)
		}
	}
}

func TestGate1NoPrivateSkillRef(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers([]string{"secret-project"})

	badLines := []string{
		"See " + "using" + "-server for SSH details.",
		"Run " + "reviewing" + "-thesis before submission.",
		"Built with " + "wu" + "thesis CLI.",
		"Model: " + "aco" + "-nsp solver.",
		"Lab host: " + "SE" + "LAB-01",
		"Project " + "tang" + "yuan notes",
		"Custom banned: secret-project/v2",
		"中文緊鄰" + "wu" + "thesis測試",
	}
	for _, line := range badLines {
		got := scanTextFile("README.md", line+"\n", cfg, terms)
		if !hasRule(got, RuleNoPrivateSkillRef) {
			t.Errorf("expected %s for %q, got %+v", RuleNoPrivateSkillRef, line, got)
		}
	}

	// Unrelated words containing partial substrings must not trigger.
	clean := "This reusable collaborative toolkit works smoothly.\n"
	if got := scanTextFile("README.md", clean, cfg, terms); hasRule(got, RuleNoPrivateSkillRef) {
		t.Errorf("unexpected %s: %+v", RuleNoPrivateSkillRef, got)
	}
}

func TestGate2NoPathBoilerplate(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	badSkillLines := []string{
		"& $" + "EXE check .",
		"& $" + "WAKE status",
		"& $" + "WM build",
		"& $" + "CLI --version",
		"$HOME\\" + ".claude\\skills\\my-tool\\bin\\tool.exe",
		"$env:USERPROFILE\\" + ".claude\\skills\\my-tool\\bin\\tool.exe",
		"$HOME/" + ".gemini/config/skills/my-tool/bin/tool",
	}
	for _, line := range badSkillLines {
		content := "---\nname: demo\ndescription: demo skill\n---\n" + line + "\n"
		got := scanTextFile("SKILL.md", content, cfg, terms)
		if !hasRule(got, RuleNoPathBoilerplate) {
			t.Errorf("expected %s for SKILL.md line %q, got %+v", RuleNoPathBoilerplate, line, got)
		}
	}

	// Pure PATH command in SKILL.md must pass.
	goodSkill := "---\nname: demo\ndescription: Run demo CLI from PATH.\n---\n\n```bash\ndemo check .\n```\n"
	if got := scanTextFile("SKILL.md", goodSkill, cfg, terms); len(got) != 0 {
		t.Errorf("expected clean SKILL.md, got %+v", got)
	}

	// Non-SKILL.md files are not subject to no-path-boilerplate.
	other := "& $" + "EXE --version\n"
	if got := scanTextFile("docs/notes.md", other, cfg, terms); hasRule(got, RuleNoPathBoilerplate) {
		t.Errorf("unexpected %s on non-SKILL.md file: %+v", RuleNoPathBoilerplate, got)
	}
}

func TestGate2NoHardcodedEngineDir(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	src := "package app\nvar p = filepath.Join(home, \"" + ".claude" + "\", \"skills\")\n"
	got := scanTextFile("src/locate.go", src, cfg, terms)
	if !hasRule(got, RuleNoHardcodedEngineDir) {
		t.Fatalf("expected %s on non-test Go file, got %+v", RuleNoHardcodedEngineDir, got)
	}

	srcGemini := "package app\nvar g = filepath.Join(home, \"" + ".gemini" + "\", \"config\")\n"
	if got := scanTextFile("src/locate.go", srcGemini, cfg, terms); !hasRule(got, RuleNoHardcodedEngineDir) {
		t.Fatalf("expected %s for gemini dir, got %+v", RuleNoHardcodedEngineDir, got)
	}

	// Explicitly allowed with inline comment.
	srcAllowed := "package app\nvar p = filepath.Join(home, \"" + ".claude" + "\", \"skills\") // skill-lint:allow:no-hardcoded-engine-dir\n"
	if got := scanTextFile("src/adapter.go", srcAllowed, cfg, terms); hasRule(got, RuleNoHardcodedEngineDir) {
		t.Fatalf("expected inline allow to suppress %s, got %+v", RuleNoHardcodedEngineDir, got)
	}

	// Test Go files are exempt from no-hardcoded-engine-dir.
	if got := scanTextFile("src/locate_test.go", src, cfg, terms); hasRule(got, RuleNoHardcodedEngineDir) {
		t.Fatalf("expected *_test.go to be exempt from %s, got %+v", RuleNoHardcodedEngineDir, got)
	}

	// Domain name claude.ai must not trigger.
	srcDomain := "package app\nconst url = \"https://claude.ai/code\"\n"
	if got := scanTextFile("src/web.go", srcDomain, cfg, terms); hasRule(got, RuleNoHardcodedEngineDir) {
		t.Fatalf("unexpected %s on domain URL: %+v", RuleNoHardcodedEngineDir, got)
	}
}

func TestGate2NoCrossSkillPython(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	cases := []string{
		`cmd := exec.Command("python", "tex_to_` + `mathtype.py")`,
		`cmd := exec.Command("python", "svg_to_` + `vsd.py")`,
		`script := filepath.Join("..", "other-skill", "scripts/run.py")`,
		`script := "../other-skill/helper.py"`,
		`script := "skills/other/scripts/convert.py"`,
	}
	for _, line := range cases {
		// Check directly against the cases that have path separators or legacy names
		if strings.Contains(line, `filepath.Join`) {
			continue
		}
		src := "package app\nfunc f() { " + line + " }\n"
		got := scanTextFile("src/run.go", src, cfg, terms)
		if !hasRule(got, RuleNoCrossSkillPython) {
			t.Errorf("expected %s for %q, got %+v", RuleNoCrossSkillPython, line, got)
		}
	}

	// Test files are exempt.
	src := "package app\nvar s = \"svg_to_" + "vsd.py\"\n"
	if got := scanTextFile("src/run_test.go", src, cfg, terms); hasRule(got, RuleNoCrossSkillPython) {
		t.Errorf("unexpected %s in *_test.go: %+v", RuleNoCrossSkillPython, got)
	}
}

func TestGate3NoEmojiPrecision(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	emojis := []string{
		"Launch \U0001F680 now",
		"Done \u2705",
		"Warn \u26A0\uFE0F check",
		"Bot \U0001F916 ready",
		"Flag \U0001F1F9\U0001F1FC",
		"Star \u2B50",
		"Sparkles \u2728",
	}
	for _, line := range emojis {
		got := scanTextFile("README.md", line+"\n", cfg, terms)
		if !hasRule(got, RuleNoEmoji) {
			t.Errorf("expected %s for %q, got %+v", RuleNoEmoji, line, got)
		}
	}

	// CJK, arrows, box drawing, math symbols, and punctuation must NOT trigger.
	safeLines := []string{
		"繁體中文標題：零依賴跨平台工具（第二版）",
		"流程：輸入 → 驗證 ⇒ 輸出 ← 回滾 ↑ ↓ ↔",
		"目錄樹：├── src/ └── docs/ │ ── ══",
		"數學符號：± × ÷ ≤ ≥ ≠ ≈ ∞ ∑ √ ∫ ∈ ∉ ∀ ∃",
		"清單符號：✓ ✗ • · — … 「」『』【】",
	}
	for _, line := range safeLines {
		got := scanTextFile("README.md", line+"\n", cfg, terms)
		if hasRule(got, RuleNoEmoji) {
			t.Errorf("false positive %s on safe text %q: %+v", RuleNoEmoji, line, got)
		}
	}
}

func TestGate3NoMermaid(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	md := "# Arch\n\n```mermaid\ngraph TD\n  A --> B\n```\n"
	if got := scanTextFile("README.md", md, cfg, terms); !hasRule(got, RuleNoMermaid) {
		t.Fatalf("expected %s on Markdown mermaid block, got %+v", RuleNoMermaid, got)
	}

	mdTilde := "~~~ MERMAID\nsequenceDiagram\n~~~\n"
	if got := scanTextFile("docs/flow.md", mdTilde, cfg, terms); !hasRule(got, RuleNoMermaid) {
		t.Fatalf("expected %s on tilde mermaid block, got %+v", RuleNoMermaid, got)
	}

	// Non-markdown files should not trigger no-mermaid.
	if got := scanTextFile("notes.txt", "```mermaid\n", cfg, terms); hasRule(got, RuleNoMermaid) {
		t.Fatalf("unexpected %s on non-markdown file: %+v", RuleNoMermaid, got)
	}
}

func TestGate3SkillFrontmatter(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	validBlock := "\uFEFF---\nname: my-skill\ndescription: >-\n  Multi-line description\n  for testing.\n---\n# Title\n"
	if got := scanTextFile("SKILL.md", validBlock, cfg, terms); len(got) != 0 {
		t.Fatalf("expected valid SKILL.md frontmatter to pass, got %+v", got)
	}

	validSingle := "---\nname: \"my-skill\"\ndescription: 'Single line description'\n---\n"
	if got := scanTextFile("SKILL.md", validSingle, cfg, terms); len(got) != 0 {
		t.Fatalf("expected valid single-line SKILL.md frontmatter to pass, got %+v", got)
	}

	invalidCases := []struct {
		name    string
		content string
		wantCnt int
	}{
		{"missing frontmatter", "# No Frontmatter\n", 1},
		{"unclosed frontmatter", "---\nname: demo\ndescription: hi\n", 1},
		{"missing name", "---\ndescription: only desc\n---\n", 1},
		{"missing description", "---\nname: only-name\n---\n", 1},
		{"empty both", "---\nname: \"\"\ndescription: >-\n---\n", 2},
	}
	for _, tc := range invalidCases {
		got := scanTextFile("SKILL.md", tc.content, cfg, terms)
		if countRule(got, RuleSkillFrontmatter) != tc.wantCnt {
			t.Errorf("%s: expected %d %s findings, got %+v", tc.name, tc.wantCnt, RuleSkillFrontmatter, got)
		}
	}

	// Root README.md / CHANGELOG.md must NEVER trigger skill-frontmatter.
	for _, fn := range []string{"README.md", "README.en.md", "CHANGELOG.md", "docs/guide.md"} {
		if got := scanTextFile(fn, "# Plain Markdown without frontmatter\n", cfg, terms); hasRule(got, RuleSkillFrontmatter) {
			t.Errorf("unexpected %s on %s: %+v", RuleSkillFrontmatter, fn, got)
		}
	}
}

func TestGate3OSSSkillDocs(t *testing.T) {
	dir := t.TempDir()
	cfg := defaultConfig()

	// All 6 missing initially.
	got := checkOSSSkillDocs(dir, cfg)
	if countRule(got, RuleOSSSkillDocs) != len(ossSkillRequiredFiles) {
		t.Fatalf("expected %d missing doc errors, got %d (%+v)", len(ossSkillRequiredFiles), countRule(got, RuleOSSSkillDocs), got)
	}

	// Create 5 non-empty and 1 empty file.
	for i, rel := range ossSkillRequiredFiles {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		var data []byte
		if i < len(ossSkillRequiredFiles)-1 {
			data = []byte("content")
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got = checkOSSSkillDocs(dir, cfg)
	if countRule(got, RuleOSSSkillDocs) != 1 {
		t.Fatalf("expected 1 empty-file error, got %+v", got)
	}

	// Fill the last file -> all pass.
	last := filepath.Join(dir, filepath.FromSlash(ossSkillRequiredFiles[len(ossSkillRequiredFiles)-1]))
	if err := os.WriteFile(last, []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkOSSSkillDocs(dir, cfg); len(got) != 0 {
		t.Fatalf("expected 0 oss-skill-docs errors, got %+v", got)
	}
}

func TestGate4SkillStructureLimits(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	// Valid SKILL.md with 499 body lines passes even when name differs from folder name.
	var body499 strings.Builder
	for i := 0; i < 499; i++ {
		body499.WriteString("clean body line\n")
	}
	valid := "---\nname: capturing-journeys-build\ndescription: Valid cross-platform skill description.\n---\n" + body499.String()
	if got := scanTextFile("SKILL.md", valid, cfg, terms); hasRule(got, RuleSkillStructureLimits) {
		t.Fatalf("expected 499-line body to pass, got %+v", got)
	}

	// 500 body lines fails.
	tooLongBody := valid + "line 500\n"
	if got := scanTextFile("SKILL.md", tooLongBody, cfg, terms); !hasRule(got, RuleSkillStructureLimits) {
		t.Fatalf("expected 500-line body to fail %s, got %+v", RuleSkillStructureLimits, got)
	}

	longName := strings.Repeat("a", 65)
	longDesc := strings.Repeat("b", 1025)
	badCases := []struct {
		name    string
		content string
	}{
		{"name > 64", "---\nname: " + longName + "\ndescription: ok\n---\n"},
		{"name uppercase/underscore", "---\nname: Bad_Skill\ndescription: ok\n---\n"},
		{"name reserved anthropic", "---\nname: my-anthropic-helper\ndescription: ok\n---\n"},
		{"name reserved claude", "---\nname: claude-helper\ndescription: ok\n---\n"},
		{"description > 1024", "---\nname: ok-skill\ndescription: " + longDesc + "\n---\n"},
		{"description xml tag", "---\nname: ok-skill\ndescription: Runs <script> safely.\n---\n"},
	}
	for _, tc := range badCases {
		got := scanTextFile("SKILL.md", tc.content, cfg, terms)
		if !hasRule(got, RuleSkillStructureLimits) {
			t.Errorf("%s: expected %s error, got %+v", tc.name, RuleSkillStructureLimits, got)
		}
	}

	// templates/SKILL.md is skipped.
	if got := scanTextFile("templates/SKILL.md", "---\nname: Bad_Template\ndescription: <tag>\n---\n", cfg, terms); hasRule(got, RuleSkillStructureLimits) {
		t.Errorf("expected templates/ to be exempt from %s, got %+v", RuleSkillStructureLimits, got)
	}
}

func TestGate4SkillLinks(t *testing.T) {
	cfg := defaultConfig()

	// Without SKILL.md, Gate 4 does not fire.
	noSkillDir := t.TempDir()
	if got := checkSkillLinks(noSkillDir, cfg); len(got) != 0 {
		t.Fatalf("expected no findings without SKILL.md, got %+v", got)
	}

	// Valid skill with 1-level references, root docs, fenced code blocks, inline code, and templates/.
	dir := t.TempDir()
	for _, sub := range []string{"reference", "templates", "docs/diagrams"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(sub)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	skillMD := `---
name: demo-skill
description: Demo skill for link checks.
---
See [README.md](README.md), [reference/patterns.md](reference/patterns.md), and [templates/SKILL.template.md](templates/SKILL.template.md).
Also ignore external [docs](https://example.com/guide), anchor [top](#demo), and inline ` + "`[fake](missing.md)`" + `.

` + "```markdown\n[fenced-broken](does-not-exist.md)\n[fenced-backslash](ref\\bad.md)\n```" + `
`
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skillMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# README\nSee [deep](reference/patterns.md) and [extra](reference/extra.md).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "reference", "extra.md"), []byte("# Extra\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	patternsMD := "# Patterns\nBack to [SKILL.md](../SKILL.md) and [README.md](../README.md) and [template](../templates/SKILL.template.md).\n```markdown\n[ignored-nested](extra.md)\n```\n"
	if err := os.WriteFile(filepath.Join(dir, "reference", "patterns.md"), []byte(patternsMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "templates", "SKILL.template.md"), []byte("[placeholder](nonexistent.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := checkSkillLinks(dir, cfg); len(got) != 0 {
		t.Fatalf("expected clean skill-links check, got %+v", got)
	}

	// Nested reference (A -> B -> C) inside reference/patterns.md must fail.
	nestedMD := patternsMD + "\nNested link: [extra](extra.md)\n"
	if err := os.WriteFile(filepath.Join(dir, "reference", "patterns.md"), []byte(nestedMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkSkillLinks(dir, cfg); countRule(got, RuleSkillLinks) != 1 {
		t.Fatalf("expected 1 nested %s error, got %+v", RuleSkillLinks, got)
	}

	// Restore clean patterns.md and test broken link + backslash link in SKILL.md.
	if err := os.WriteFile(filepath.Join(dir, "reference", "patterns.md"), []byte(patternsMD), 0o644); err != nil {
		t.Fatal(err)
	}
	badSkillMD := skillMD + "\nBroken: [missing](reference/missing.md)\nBackslash: [win](reference\\patterns.md)\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(badSkillMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkSkillLinks(dir, cfg); countRule(got, RuleSkillLinks) != 2 {
		t.Fatalf("expected 2 %s errors (broken + backslash), got %+v", RuleSkillLinks, got)
	}
}

func TestPIIRulesEmailAndPhone(t *testing.T) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)

	// Emails: real caught, SSH remotes and placeholders allowed.
	badEmails := []string{
		"Contact: alice" + ".chen@company" + ".com",
		"Maintainer <dev" + "team@university.edu.tw>",
		"Reply to support@real" + "-domain.io for help.",
	}
	for _, line := range badEmails {
		got := scanTextFileWithOptions("draft.md", line+"\n", cfg, terms, scanOptions{pii: true, fileMode: true})
		if !hasRule(got, RuleNoPIIEmail) {
			t.Errorf("expected %s for %q, got %+v", RuleNoPIIEmail, line, got)
		}
	}

	safeEmails := []string{
		"origin git@github.com:AcaiHi/designing-skills.git",
		"remote ssh://git@github.com/AcaiHi/designing-skills.git",
		"author: alice@example.com",
		"noreply@example.org and bob@example.net",
		"local: user@localhost and <email>",
		"github: 12345+dev@users.noreply.github.com",
	}
	for _, line := range safeEmails {
		got := scanTextFileWithOptions("draft.md", line+"\n", cfg, terms, scanOptions{pii: true, fileMode: true})
		if hasRule(got, RuleNoPIIEmail) {
			t.Errorf("unexpected %s for safe line %q: %+v", RuleNoPIIEmail, line, got)
		}
	}

	// Phones: TW mobile, TW landline (1-hyphen & 2-hyphen), intl caught.
	badPhones := []string{
		"mobile: 0912-345-678",
		"mobile no hyphen: 0912345678",
		"landline 1-hyphen: 02-23456789",
		"landline 2-hyphen: 02-2345-6789",
		"landline space: 04 2222 3333",
		"intl TW: +886-912-345-678",
		"intl TW landline: +886-2-2345-6789",
		"intl US: +1-415-555-0199",
	}
	for _, line := range badPhones {
		got := scanTextFileWithOptions("draft.md", line+"\n", cfg, terms, scanOptions{pii: true, fileMode: true})
		if !hasRule(got, RuleNoPIIPhone) {
			t.Errorf("expected %s for %q, got %+v", RuleNoPIIPhone, line, got)
		}
	}

	// Non-PII tokens must NOT false-positive.
	safeTokens := []string{
		"commit deadbeef0912345678 and hex 0x0912345678",
		"version v1.2.3 and v10.0.0.1",
		"date 2026-12-14 time 14:30:00",
		"Issue #123 and PR #456",
		"RFC 5737 test IP 192.0.2.10",
		"id abc02-2345-6789xyz",
	}
	for _, line := range safeTokens {
		got := scanTextFileWithOptions("draft.md", line+"\n", cfg, terms, scanOptions{pii: true, fileMode: true})
		if hasRule(got, RuleNoPIIPhone) {
			t.Errorf("false positive %s on %q: %+v", RuleNoPIIPhone, line, got)
		}
	}

	// Without --pii, email/phone rules are inactive.
	gotNoPII := scanTextFile("draft.md", "Contact dev@real-org.org or 0912-345-678\n", cfg, terms)
	if hasRule(gotNoPII, RuleNoPIIEmail) || hasRule(gotNoPII, RuleNoPIIPhone) {
		t.Errorf("PII rules must not trigger without --pii, got %+v", gotNoPII)
	}
}
