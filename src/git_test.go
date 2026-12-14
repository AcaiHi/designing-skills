package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func initTestGitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git binary not found in PATH")
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Test Author")
	runGit(t, dir, "config", "user.email", "test@example.com")
	return dir
}

func TestGitLogCleanAndCoAuthored(t *testing.T) {
	dir := initTestGitRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Clean Repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "feat: add clean readme")

	rep, err := Run(Options{Root: dir, GitLog: true, GitLogSet: true})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !rep.Passed {
		t.Fatalf("expected clean repo to pass, got findings: %+v", rep.Findings)
	}

	// Add commit with Co-Authored-By trailer.
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "notes.txt")
	runGit(t, dir, "commit", "-m", "feat: add notes\n\nCo-Authored-By: Bot <bot@example.com>")

	rep, err = Run(Options{Root: dir, GitLog: true, GitLogSet: true})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if rep.Passed || !hasRule(rep.Findings, RuleNoCoAuthoredBy) {
		t.Fatalf("expected %s error, got %+v", RuleNoCoAuthoredBy, rep.Findings)
	}

	// Disabling git-log skips commit check.
	repSkip, err := Run(Options{Root: dir, GitLog: false, GitLogSet: true})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if hasRule(repSkip.Findings, RuleNoCoAuthoredBy) {
		t.Fatalf("expected --no-git-log to skip %s, got %+v", RuleNoCoAuthoredBy, repSkip.Findings)
	}
}

func TestTrackedBinariesGitAndNonGit(t *testing.T) {
	dir := initTestGitRepo(t)

	// Track a .exe and a __pycache__/.pyc file.
	if err := os.WriteFile(filepath.Join(dir, "tool.exe"), []byte{0, 1, 2, 3}, 0o644); err != nil {
		t.Fatal(err)
	}
	pycache := filepath.Join(dir, "pkg", "__pycache__")
	if err := os.MkdirAll(pycache, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pycache, "mod.pyc"), []byte{0, 1, 2}, 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "tool.exe", "pkg/__pycache__/mod.pyc")
	runGit(t, dir, "commit", "-m", "chore: test binary detection")

	rep, err := Run(Options{Root: dir})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if countRule(rep.Findings, RuleNoTrackedBinaries) != 2 {
		t.Fatalf("expected 2 %s findings, got %+v", RuleNoTrackedBinaries, rep.Findings)
	}

	// Non-git directory: excludes bin/ but flags stray .dll outside bin/.
	nonGit := t.TempDir()
	if err := os.MkdirAll(filepath.Join(nonGit, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nonGit, "bin", "ignored.exe"), []byte{0, 1}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nonGit, "stray.dll"), []byte{0, 1}, 0o644); err != nil {
		t.Fatal(err)
	}
	findings := checkTrackedBinaries(nonGit, defaultConfig())
	if countRule(findings, RuleNoTrackedBinaries) != 1 || findings[0].File != "stray.dll" {
		t.Fatalf("expected only stray.dll flagged in non-git dir, got %+v", findings)
	}
}

func TestNonGitExplicitGitLogWarning(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Clean\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := Run(Options{Root: dir, GitLog: true, GitLogSet: true, Strict: false})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !rep.Passed || rep.Warnings != 1 {
		t.Fatalf("expected pass with 1 warning under non-strict, got passed=%v warnings=%d findings=%+v", rep.Passed, rep.Warnings, rep.Findings)
	}

	repStrict, err := Run(Options{Root: dir, GitLog: true, GitLogSet: true, Strict: true})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if repStrict.Passed || repStrict.Errors != 1 {
		t.Fatalf("expected strict mode to promote warning to error, got %+v", repStrict)
	}
}
