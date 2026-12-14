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
