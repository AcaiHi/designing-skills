package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIVersionAndHelp(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}, {"-v"}} {
		var out, errBuf bytes.Buffer
		code := runCLI(args, &out, &errBuf)
		if code != 0 {
			t.Errorf("args %v: exit=%d, want 0", args, code)
		}
		if !strings.HasPrefix(out.String(), "skill-lint ") {
			t.Errorf("args %v: unexpected stdout %q", args, out.String())
		}
	}

	var out, errBuf bytes.Buffer
	if code := runCLI([]string{"--help"}, &out, &errBuf); code != 0 {
		t.Errorf("--help exit=%d, want 0", code)
	}
	if !strings.Contains(out.String(), "Usage:") {
		t.Errorf("expected Usage in help output, got %q", out.String())
	}
}

func TestCLIErrorExitCodes(t *testing.T) {
	cases := [][]string{
		{},
		{"unknown-cmd"},
		{"check", "--bad-flag"},
		{"check", "--profile"},
		{"check", "--profile", "invalid"},
		{"check", "--config"},
		{"check", "--file"},
		{"check", "--pii=maybe"},
		{"check", "--file", "a.md", "dir1"},
		{"check", "--file", filepath.Join(t.TempDir(), "missing.md")},
		{"check", "--file", t.TempDir()},
		{"check", "--strict=maybe"},
		{"check", "--json=maybe"},
		{"check", "--git-log=maybe"},
		{"check", filepath.Join(t.TempDir(), "does-not-exist")},
		{"check", "dir1", "dir2"},
	}
	for _, args := range cases {
		var out, errBuf bytes.Buffer
		code := runCLI(args, &out, &errBuf)
		if code != 2 {
			t.Errorf("args %v: exit=%d, want 2 (stderr=%q)", args, code, errBuf.String())
		}
	}
}

func TestCLICheckJSONAndGitHubAnnotations(t *testing.T) {
	dir := t.TempDir()
	// Create a file with a Gate 1 violation so exit code is 1.
	badContent := "Private IP: 192." + "168.10.20\n"
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(badContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// Flags before directory + JSON output
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"check", "--json", "--profile=basic", "--no-git-log", dir}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d (stderr=%q)", code, errBuf.String())
	}
	var rep Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, out.String())
	}
	if rep.Passed || rep.Errors != 1 || len(rep.Findings) != 1 || rep.Findings[0].Rule != RuleNoPrivateIP {
		t.Fatalf("unexpected JSON report: %+v", rep)
	}

	// Text output with GitHub Actions annotations enabled
	out.Reset()
	errBuf.Reset()
	code = runCLI([]string{"check", dir, "--github-annotations", "--no-git-log"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(out.String(), "::error file=README.md,line=1,title=skill-lint [no-private-ip]::") {
		t.Fatalf("missing expected GitHub Actions annotation in output:\n%s", out.String())
	}

	// Auto-detect GITHUB_ACTIONS=true
	t.Setenv("GITHUB_ACTIONS", "true")
	out.Reset()
	code = runCLI([]string{"check", dir, "--no-git-log"}, &out, &errBuf)
	if code != 1 || !strings.Contains(out.String(), "::error ") {
		t.Fatalf("expected auto GitHub annotations when GITHUB_ACTIONS=true, code=%d out=%s", code, out.String())
	}

	// Clean repo with --profile oss-skill passes with exit 0
	cleanDir := t.TempDir()
	for _, rel := range ossSkillRequiredFiles {
		full := filepath.Join(cleanDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("clean deliverable\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	errBuf.Reset()
	code = runCLI([]string{"check", cleanDir, "--profile", "oss-skill", "--strict", "--no-git-log"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0 on clean oss-skill repo, got %d:\n%s\n%s", code, out.String(), errBuf.String())
	}
}

func TestCLIFileAndPIIModeWithLayeredConfig(t *testing.T) {
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".skill-lint.yml"), []byte("profile: oss-skill\nbanned_terms: [repo-secret]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	globalCfg := filepath.Join(t.TempDir(), "global.yml")
	if err := os.WriteFile(globalCfg, []byte("banned_terms: [global-secret]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILL_LINT_CONFIG", globalCfg)

	draftPath := filepath.Join(repo, "draft.md")

	// Clean draft referencing git SSH remote and example email passes --file --pii.
	cleanDraft := "Origin git@github.com:AcaiHi/designing-skills.git\nAuthor: user@example.com\n"
	if err := os.WriteFile(draftPath, []byte(cleanDraft), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := runCLI([]string{"check", "--file", draftPath, "--pii", "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected clean draft to pass --file --pii, got exit=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
	var rep Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	if rep.FilesScanned != 1 || !rep.Passed {
		t.Fatalf("unexpected clean --file report: %+v", rep)
	}

	// Dirty draft triggers email, phone, and layered banned_terms from both repo and SKILL_LINT_CONFIG.
	dirtyDraft := "Email: real@company.com\nPhone: 02-2345-6789\nTerm1: repo-secret\nTerm2: global-secret\n"
	if err := os.WriteFile(draftPath, []byte(dirtyDraft), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = runCLI([]string{"check", "--file=" + draftPath, "--pii", "--json"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1 for dirty draft, got %d (err=%s)", code, errBuf.String())
	}
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	if rep.Errors != 4 || !hasRule(rep.Findings, RuleNoPIIEmail) || !hasRule(rep.Findings, RuleNoPIIPhone) || countRule(rep.Findings, RuleNoPrivateSkillRef) != 2 {
		t.Fatalf("expected 4 findings (email, phone, 2 banned_terms), got %+v", rep.Findings)
	}
}
