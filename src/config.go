package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Config represents optional repository-level settings loaded from .skill-lint.yml.
type Config struct {
	Profile     string
	IgnorePaths []string
	BannedTerms []string
	AllowRules  []string
	AllowPaths  map[string][]string

	allowRuleSet map[string]bool
}

func defaultConfig() *Config {
	return &Config{
		AllowPaths:   make(map[string][]string),
		allowRuleSet: make(map[string]bool),
	}
}

// loadConfig loads a .skill-lint.yml file for a directory target.
func loadConfig(root, explicitPath string) (*Config, error) {
	cfg, _, err := loadConfigForTarget(root, false, explicitPath)
	return cfg, err
}

// loadConfigForTarget resolves configuration according to the discovery & layering contract:
//  1. Explicit --config <path>: loads that single file exclusively (ignores auto-discovery and SKILL_LINT_CONFIG).
//  2. Auto-discovery: directory mode checks <root>/.skill-lint.yml; file mode walks upward to git root or fs root.
//  3. Global overlay: when --config is empty and SKILL_LINT_CONFIG is set, merges only its banned_terms.
func loadConfigForTarget(target string, isFile bool, explicitPath string) (*Config, string, error) {
	if explicitPath != "" {
		data, err := os.ReadFile(explicitPath)
		if err != nil {
			return nil, "", fmt.Errorf("read config %s: %w", explicitPath, err)
		}
		cfg, err := parseConfigYAML(string(data))
		if err != nil {
			return nil, "", err
		}
		return cfg, filepath.Dir(explicitPath), nil
	}

	cfg := defaultConfig()
	baseDir := ""

	if !isFile {
		candidate := filepath.Join(target, ".skill-lint.yml")
		if _, err := os.Stat(candidate); err == nil {
			data, err := os.ReadFile(candidate)
			if err != nil {
				return nil, "", fmt.Errorf("read config %s: %w", candidate, err)
			}
			parsed, err := parseConfigYAML(string(data))
			if err != nil {
				return nil, "", err
			}
			cfg = parsed
			baseDir = target
		} else if !os.IsNotExist(err) {
			return nil, "", fmt.Errorf("stat config %s: %w", candidate, err)
		}
	} else {
		absFile, err := filepath.Abs(target)
		if err != nil {
			absFile = target
		}
		dir := filepath.Dir(absFile)
		foundCfg := false
		for {
			candidate := filepath.Join(dir, ".skill-lint.yml")
			if _, err := os.Stat(candidate); err == nil {
				data, err := os.ReadFile(candidate)
				if err != nil {
					return nil, "", fmt.Errorf("read config %s: %w", candidate, err)
				}
				parsed, err := parseConfigYAML(string(data))
				if err != nil {
					return nil, "", err
				}
				cfg = parsed
				baseDir = dir
				foundCfg = true
				break
			} else if !os.IsNotExist(err) {
				return nil, "", fmt.Errorf("stat config %s: %w", candidate, err)
			}

			if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
				if !foundCfg {
					baseDir = dir
				}
				break
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	if envPath := strings.TrimSpace(os.Getenv("SKILL_LINT_CONFIG")); envPath != "" {
		data, err := os.ReadFile(envPath)
		if err != nil {
			return nil, "", fmt.Errorf("read SKILL_LINT_CONFIG %s: %w", envPath, err)
		}
		overlay, err := parseConfigYAML(string(data))
		if err != nil {
			return nil, "", fmt.Errorf("SKILL_LINT_CONFIG (%s): %w", envPath, err)
		}
		cfg.BannedTerms = append(cfg.BannedTerms, overlay.BannedTerms...)
	}

	return cfg, baseDir, nil
}

// parseConfigYAML parses the minimal YAML subset supported by .skill-lint.yml
// without external dependencies.
func parseConfigYAML(content string) (*Config, error) {
	cfg := defaultConfig()
	content = strings.TrimPrefix(content, "\uFEFF")
	content = strings.ReplaceAll(content, "\r\n", "\n")

	lines := strings.Split(content, "\n")
	section := ""
	subKey := ""

	for i, raw := range lines {
		lineNum := i + 1
		cleaned := stripYAMLComment(raw)
		trimmed := strings.TrimSpace(cleaned)
		if trimmed == "" || trimmed == "---" {
			continue
		}

		indent := countLeadingSpaces(cleaned)
		if indent == 0 {
			subKey = ""
			colonIdx := strings.IndexByte(trimmed, ':')
			if colonIdx < 0 {
				return nil, fmt.Errorf(".skill-lint.yml:%d: expected key: value", lineNum)
			}
			key := strings.TrimSpace(trimmed[:colonIdx])
			val := strings.TrimSpace(trimmed[colonIdx+1:])
			switch key {
			case "profile":
				section = ""
				cfg.Profile = unquoteYAML(val)
			case "ignore_paths", "banned_terms", "allow_rules":
				section = key
				if val != "" {
					items, err := parseInlineYAMLList(val)
					if err != nil {
						return nil, fmt.Errorf(".skill-lint.yml:%d: %w", lineNum, err)
					}
					appendConfigList(cfg, key, items)
				}
			case "allow_paths":
				section = "allow_paths"
			default:
				return nil, fmt.Errorf(".skill-lint.yml:%d: unknown top-level key %q", lineNum, key)
			}
			continue
		}

		// Indented lines belong to current section.
		switch section {
		case "ignore_paths", "banned_terms", "allow_rules":
			if !strings.HasPrefix(trimmed, "-") {
				return nil, fmt.Errorf(".skill-lint.yml:%d: expected list item '- ...' under %s", lineNum, section)
			}
			item := unquoteYAML(strings.TrimSpace(strings.TrimPrefix(trimmed, "-")))
			if item != "" {
				appendConfigList(cfg, section, []string{item})
			}
		case "allow_paths":
			if strings.HasPrefix(trimmed, "-") {
				if subKey == "" {
					return nil, fmt.Errorf(".skill-lint.yml:%d: list item under allow_paths requires a rule ID key", lineNum)
				}
				item := unquoteYAML(strings.TrimSpace(strings.TrimPrefix(trimmed, "-")))
				if item != "" {
					cfg.AllowPaths[subKey] = append(cfg.AllowPaths[subKey], normalizeRelPath(item))
				}
			} else {
				colonIdx := strings.IndexByte(trimmed, ':')
				if colonIdx < 0 {
					return nil, fmt.Errorf(".skill-lint.yml:%d: expected rule ID key under allow_paths", lineNum)
				}
				subKey = strings.ToLower(strings.TrimSpace(trimmed[:colonIdx]))
				val := strings.TrimSpace(trimmed[colonIdx+1:])
				if val != "" {
					items, err := parseInlineYAMLList(val)
					if err != nil {
						return nil, fmt.Errorf(".skill-lint.yml:%d: %w", lineNum, err)
					}
					for _, it := range items {
						cfg.AllowPaths[subKey] = append(cfg.AllowPaths[subKey], normalizeRelPath(it))
					}
				}
			}
		default:
			return nil, fmt.Errorf(".skill-lint.yml:%d: unexpected indented line", lineNum)
		}
	}

	cfg.rebuildSets()
	return cfg, nil
}

func appendConfigList(cfg *Config, key string, items []string) {
	switch key {
	case "ignore_paths":
		for _, it := range items {
			cfg.IgnorePaths = append(cfg.IgnorePaths, normalizeRelPath(it))
		}
	case "banned_terms":
		cfg.BannedTerms = append(cfg.BannedTerms, items...)
	case "allow_rules":
		for _, it := range items {
			cfg.AllowRules = append(cfg.AllowRules, strings.ToLower(strings.TrimSpace(it)))
		}
	}
}

func (c *Config) rebuildSets() {
	c.allowRuleSet = make(map[string]bool, len(c.AllowRules))
	for _, r := range c.AllowRules {
		if r != "" {
			c.allowRuleSet[strings.ToLower(r)] = true
		}
	}
}

func (c *Config) isRuleAllowed(ruleID, relPath string) bool {
	if c == nil {
		return false
	}
	id := strings.ToLower(ruleID)
	if c.allowRuleSet[id] {
		return true
	}
	if patterns, ok := c.AllowPaths[id]; ok {
		for _, pat := range patterns {
			if matchRelPattern(pat, relPath) {
				return true
			}
		}
	}
	return false
}

func (c *Config) isPathIgnored(relPath string) bool {
	if c == nil {
		return false
	}
	for _, pat := range c.IgnorePaths {
		if matchRelPattern(pat, relPath) {
			return true
		}
	}
	return false
}

func normalizeRelPath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.TrimPrefix(p, "./")
	return p
}

// matchRelPattern matches a slash-normalized relative path against a pattern.
// Supports directory prefixes ("foo/"), exact paths, and path.Match globs.
func matchRelPattern(pattern, relPath string) bool {
	pat := normalizeRelPath(pattern)
	rel := normalizeRelPath(relPath)
	if pat == "" {
		return false
	}
	if strings.HasSuffix(pat, "/") {
		dir := strings.TrimSuffix(pat, "/")
		return rel == dir || strings.HasPrefix(rel, pat)
	}
	if rel == pat || strings.HasPrefix(rel, pat+"/") {
		return true
	}
	if ok, err := path.Match(pat, rel); err == nil && ok {
		return true
	}
	if !strings.Contains(pat, "/") {
		if ok, err := path.Match(pat, path.Base(rel)); err == nil && ok {
			return true
		}
	}
	return false
}

func countLeadingSpaces(s string) int {
	n := 0
	for _, ch := range s {
		if ch == ' ' {
			n++
		} else if ch == '\t' {
			n += 2
		} else {
			break
		}
	}
	return n
}

func stripYAMLComment(line string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if ch == '#' && !inSingle && !inDouble {
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return line[:i]
			}
		}
	}
	return line
}

func unquoteYAML(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func parseInlineYAMLList(val string) ([]string, error) {
	val = strings.TrimSpace(val)
	if !strings.HasPrefix(val, "[") || !strings.HasSuffix(val, "]") {
		return nil, fmt.Errorf("expected inline list [...] or block list, got %q", val)
	}
	inner := strings.TrimSpace(val[1 : len(val)-1])
	if inner == "" {
		return nil, nil
	}
	parts := strings.Split(inner, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		it := unquoteYAML(p)
		if it != "" {
			out = append(out, it)
		}
	}
	return out, nil
}
