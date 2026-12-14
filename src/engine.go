package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	ProfileBasic    = "basic"
	ProfileOSSSkill = "oss-skill"
)

// Options configures a single skill-lint check execution.
type Options struct {
	Root       string
	File       string // single-file / draft check mode (--file <path>)
	PII        bool   // strict PII sanitization mode (--pii)
	Profile    string // "basic" or "oss-skill" (empty defaults to config or basic)
	ProfileSet bool
	Strict     bool
	GitLog     bool
	GitLogSet  bool
	ConfigPath string
	Version    string
}

var skipWalkDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".venv":        true,
	"venv":         true,
	"dist":         true,
	"build":        true,
	"__pycache__":  true,
}

var binarySkipExts = map[string]bool{
	".png":   true,
	".jpg":   true,
	".jpeg":  true,
	".gif":   true,
	".webp":  true,
	".ico":   true,
	".bmp":   true,
	".pdf":   true,
	".zip":   true,
	".tar":   true,
	".gz":    true,
	".7z":    true,
	".exe":   true,
	".dll":   true,
	".so":    true,
	".dylib": true,
	".pyc":   true,
	".vsd":   true,
	".vsdx":  true,
	".docx":  true,
	".doc":   true,
	".pptx":  true,
	".xlsx":  true,
	".woff":  true,
	".woff2": true,
	".ttf":   true,
	".otf":   true,
	".mp3":   true,
	".mp4":   true,
	".wav":   true,
}

// Run executes all configured hygiene checks against opts.Root (or opts.File) and returns a Report.
func Run(opts Options) (*Report, error) {
	start := time.Now()

	if opts.File != "" {
		return runSingleFile(opts, start)
	}

	root := opts.Root
	if root == "" {
		root = "."
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("stat target %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("target %q is not a directory", root)
	}

	cfg, _, err := loadConfigForTarget(root, false, opts.ConfigPath)
	if err != nil {
		return nil, err
	}

	profile, err := resolveProfile(cfg, opts)
	if err != nil {
		return nil, err
	}

	terms := compileTermMatchers(cfg.BannedTerms)
	ver := opts.Version
	if ver == "" {
		ver = version
	}

	rep := &Report{
		Version:  ver,
		Profile:  profile,
		Root:     root,
		Findings: []Finding{},
	}

	scanOpts := scanOptions{pii: opts.PII}

	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relFS, err := filepath.Rel(root, p)
		if err != nil || relFS == "." {
			return nil
		}
		rel := normalizeRelPath(relFS)

		// Skip .git whether it is a directory (normal repo) or a regular file (git worktree pointer).
		if strings.EqualFold(d.Name(), ".git") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if skipWalkDirs[strings.ToLower(d.Name())] {
				return filepath.SkipDir
			}
			if cfg.isPathIgnored(rel + "/") {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip symlinks to avoid cycles or escaping the repo.
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if cfg.isPathIgnored(rel) {
			return nil
		}
		if binarySkipExts[strings.ToLower(path.Ext(rel))] {
			return nil
		}

		data, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", rel, err)
		}
		if isLikelyBinary(data) {
			return nil
		}

		rep.FilesScanned++
		rep.Findings = append(rep.Findings, scanTextFileWithOptions(rel, string(data), cfg, terms, scanOpts)...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Gate 3: tracked binaries
	rep.Findings = append(rep.Findings, checkTrackedBinaries(root, cfg)...)

	// Gate 3: git commit history check (enabled explicitly via --git-log, or automatically inside git repos unless disabled)
	runGitLog := false
	if opts.GitLogSet {
		runGitLog = opts.GitLog
	} else if isGitRepo(root) {
		runGitLog = true
	}
	if runGitLog {
		rep.Findings = append(rep.Findings, checkGitLog(root, cfg, opts.GitLogSet && opts.GitLog)...)
	}

	// Gate 3: oss-skill required docs
	if profile == ProfileOSSSkill {
		rep.Findings = append(rep.Findings, checkOSSSkillDocs(root, cfg)...)
	}

	// Gate 4: SKILL.md relative links and 1-level reference structure
	rep.Findings = append(rep.Findings, checkSkillLinks(root, cfg)...)

	rep.finalize(opts.Strict, time.Since(start))
	return rep, nil
}

func runSingleFile(opts Options, start time.Time) (*Report, error) {
	info, err := os.Stat(opts.File)
	if err != nil {
		return nil, fmt.Errorf("stat file %q: %w", opts.File, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("--file target %q is a directory", opts.File)
	}

	cfg, baseDir, err := loadConfigForTarget(opts.File, true, opts.ConfigPath)
	if err != nil {
		return nil, err
	}

	profile, err := resolveProfile(cfg, opts)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(opts.File)
	if err != nil {
		return nil, fmt.Errorf("read file %q: %w", opts.File, err)
	}
	if isLikelyBinary(data) {
		return nil, fmt.Errorf("--file target %q appears to be binary", opts.File)
	}

	relPath := filepath.Base(opts.File)
	if baseDir != "" {
		absFile, absErr := filepath.Abs(opts.File)
		absBase, baseErr := filepath.Abs(baseDir)
		if absErr == nil && baseErr == nil {
			if rel, relErr := filepath.Rel(absBase, absFile); relErr == nil && !strings.HasPrefix(rel, "..") {
				relPath = normalizeRelPath(rel)
			}
		}
	}

	terms := compileTermMatchers(cfg.BannedTerms)
	ver := opts.Version
	if ver == "" {
		ver = version
	}

	rep := &Report{
		Version:      ver,
		Profile:      profile,
		Root:         opts.File,
		FilesScanned: 1,
		Findings:     []Finding{},
	}

	if !cfg.isPathIgnored(relPath) {
		rep.Findings = append(rep.Findings, scanTextFileWithOptions(relPath, string(data), cfg, terms, scanOptions{
			pii:      opts.PII,
			fileMode: true,
		})...)
	}

	if opts.GitLogSet && opts.GitLog {
		gitDir := filepath.Dir(opts.File)
		if baseDir != "" {
			gitDir = baseDir
		}
		rep.Findings = append(rep.Findings, checkGitLog(gitDir, cfg, true)...)
	}

	rep.finalize(opts.Strict, time.Since(start))
	return rep, nil
}

func resolveProfile(cfg *Config, opts Options) (string, error) {
	profile := ProfileBasic
	if cfg.Profile != "" {
		profile = strings.ToLower(strings.TrimSpace(cfg.Profile))
	}
	if opts.ProfileSet && opts.Profile != "" {
		profile = strings.ToLower(strings.TrimSpace(opts.Profile))
	}
	if profile != ProfileBasic && profile != ProfileOSSSkill {
		return "", fmt.Errorf("invalid profile %q: expected %q or %q", profile, ProfileBasic, ProfileOSSSkill)
	}
	return profile, nil
}

func isLikelyBinary(data []byte) bool {
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	return bytes.IndexByte(sample, 0) >= 0
}
