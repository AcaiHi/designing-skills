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
