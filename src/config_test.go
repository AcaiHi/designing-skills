package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseConfigYAML(t *testing.T) {
	yamlText := `
# Repository config
profile: oss-skill
ignore_paths:
  - fixtures/
  - "*.generated.md"
banned_terms: ["internal-codename", "legacy-tool"]
allow_rules:
  - no-private-ip
allow_paths:
  no-hardcoded-engine-dir:
    - src/adapter.go
    - src/legacy/*.go
  no-personal-hub: [docs/migration.md]
`
	cfg, err := parseConfigYAML(yamlText)
	if err != nil {
		t.Fatalf("parseConfigYAML failed: %v", err)
	}
	if cfg.Profile != "oss-skill" {
		t.Errorf("Profile = %q, want oss-skill", cfg.Profile)
	}
	if !cfg.isPathIgnored("fixtures/sample.txt") {
		t.Errorf("expected fixtures/sample.txt to be ignored")
	}
	if !cfg.isPathIgnored("docs/api.generated.md") {
		t.Errorf("expected *.generated.md to be ignored")
	}
	if cfg.isPathIgnored("src/main.go") {
		t.Errorf("did not expect src/main.go to be ignored")
	}
	if len(cfg.BannedTerms) != 2 || cfg.BannedTerms[0] != "internal-codename" {
		t.Errorf("unexpected BannedTerms: %+v", cfg.BannedTerms)
	}
	if !cfg.isRuleAllowed(RuleNoPrivateIP, "anything.go") {
		t.Errorf("expected no-private-ip to be globally allowed")
	}
	if !cfg.isRuleAllowed(RuleNoHardcodedEngineDir, "src/adapter.go") {
		t.Errorf("expected src/adapter.go allowed for no-hardcoded-engine-dir")
	}
	if !cfg.isRuleAllowed(RuleNoHardcodedEngineDir, "src/legacy/hook.go") {
		t.Errorf("expected src/legacy/hook.go allowed for no-hardcoded-engine-dir")
	}
	if cfg.isRuleAllowed(RuleNoHardcodedEngineDir, "src/other.go") {
		t.Errorf("did not expect src/other.go allowed for no-hardcoded-engine-dir")
	}
	if !cfg.isRuleAllowed(RuleNoPersonalHub, "docs/migration.md") {
		t.Errorf("expected docs/migration.md allowed for no-personal-hub")
	}
}

func TestParseConfigYAMLErrors(t *testing.T) {
	badInputs := []string{
		"unknown_key: foo\n",
		"not_a_key_value_line\n",
		"ignore_paths:\n  not_a_list_item\n",
		"allow_paths:\n  - orphan-item\n",
		"  indented_without_section: 1\n",
		"banned_terms: not-a-list\n",
	}
	for _, in := range badInputs {
		if _, err := parseConfigYAML(in); err == nil {
			t.Errorf("expected parse error for %q, got nil", in)
		}
	}
}

func TestLoadConfigDefaultAndExplicit(t *testing.T) {
	dir := t.TempDir()

	// Missing default config returns empty default config without error.
	cfg, err := loadConfig(dir, "")
	if err != nil {
		t.Fatalf("expected nil error when .skill-lint.yml absent, got %v", err)
	}
	if cfg.Profile != "" {
		t.Errorf("expected empty default profile, got %q", cfg.Profile)
	}

	// Missing explicit config returns error.
	if _, err := loadConfig(dir, filepath.Join(dir, "missing.yml")); err == nil {
		t.Fatalf("expected error for missing explicit config")
	}

	// Auto-discovered .skill-lint.yml works.
	cfgFile := filepath.Join(dir, ".skill-lint.yml")
	if err := os.WriteFile(cfgFile, []byte("profile: basic\nbanned_terms:\n  - custom-secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = loadConfig(dir, "")
	if err != nil {
		t.Fatalf("auto load failed: %v", err)
	}
	if len(cfg.BannedTerms) != 1 || cfg.BannedTerms[0] != "custom-secret" {
		t.Fatalf("unexpected auto-loaded config: %+v", cfg)
	}
}

func TestConfigLayeringAndFileModeDiscovery(t *testing.T) {
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	repoCfg := `
profile: oss-skill
ignore_paths:
  - fixtures/
banned_terms:
  - repo-secret
allow_rules:
  - no-emoji
allow_paths:
  no-private-ip:
    - docs/net.md
`
	if err := os.WriteFile(filepath.Join(repo, ".skill-lint.yml"), []byte(repoCfg), 0o644); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(repo, "docs", "drafts")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	draftFile := filepath.Join(subDir, "note.md")
	if err := os.WriteFile(draftFile, []byte("clean\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Global SKILL_LINT_CONFIG should merge ONLY banned_terms, preserving repo profile/allow_rules/ignore_paths/allow_paths.
	globalFile := filepath.Join(t.TempDir(), "global-lint.yml")
	globalCfg := `
profile: basic
ignore_paths:
  - should-not-merge/
banned_terms:
  - global-secret-host
allow_rules:
  - no-private-ip
allow_paths:
  no-local-abs-path:
    - anywhere.md
`
	if err := os.WriteFile(globalFile, []byte(globalCfg), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILL_LINT_CONFIG", globalFile)

	cfg, baseDir, err := loadConfigForTarget(draftFile, true, "")
	if err != nil {
		t.Fatalf("loadConfigForTarget failed: %v", err)
	}
	if baseDir != repo {
		t.Errorf("baseDir = %q, want %q", baseDir, repo)
	}
	if cfg.Profile != "oss-skill" {
		t.Errorf("Profile = %q, want oss-skill (must not be overwritten by SKILL_LINT_CONFIG)", cfg.Profile)
	}
	if len(cfg.BannedTerms) != 2 || cfg.BannedTerms[0] != "repo-secret" || cfg.BannedTerms[1] != "global-secret-host" {
		t.Errorf("unexpected merged BannedTerms: %+v", cfg.BannedTerms)
	}
	if cfg.isPathIgnored("should-not-merge/x.md") {
		t.Errorf("SKILL_LINT_CONFIG ignore_paths must not merge")
	}
	if cfg.isRuleAllowed(RuleNoPrivateIP, "other.md") {
		t.Errorf("SKILL_LINT_CONFIG allow_rules must not merge")
	}
	if cfg.isRuleAllowed(RuleNoLocalAbsPath, "anywhere.md") {
		t.Errorf("SKILL_LINT_CONFIG allow_paths must not merge")
	}
	if !cfg.isRuleAllowed(RuleNoEmoji, "anything.md") {
		t.Errorf("repo allow_rules should be preserved")
	}

	// Explicit --config ignores SKILL_LINT_CONFIG and repo .skill-lint.yml.
	explicitFile := filepath.Join(t.TempDir(), "explicit.yml")
	if err := os.WriteFile(explicitFile, []byte("profile: basic\nbanned_terms: [only-explicit]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	expCfg, _, err := loadConfigForTarget(draftFile, true, explicitFile)
	if err != nil {
		t.Fatalf("explicit config failed: %v", err)
	}
	if len(expCfg.BannedTerms) != 1 || expCfg.BannedTerms[0] != "only-explicit" {
		t.Errorf("explicit --config must ignore SKILL_LINT_CONFIG, got %+v", expCfg.BannedTerms)
	}

	// Missing SKILL_LINT_CONFIG must return an error (exit 2).
	t.Setenv("SKILL_LINT_CONFIG", filepath.Join(t.TempDir(), "missing.yml"))
	if _, _, err := loadConfigForTarget(repo, false, ""); err == nil {
		t.Fatalf("expected error when SKILL_LINT_CONFIG points to missing file")
	}

	// Malformed SKILL_LINT_CONFIG must return an error (exit 2).
	badGlobal := filepath.Join(t.TempDir(), "bad.yml")
	if err := os.WriteFile(badGlobal, []byte("unknown_field: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILL_LINT_CONFIG", badGlobal)
	if _, _, err := loadConfigForTarget(repo, false, ""); err == nil {
		t.Fatalf("expected error when SKILL_LINT_CONFIG is malformed")
	}
}
