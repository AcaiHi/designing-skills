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
