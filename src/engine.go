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
	Root           string
	Profile        string // "basic" or "oss-skill" (empty defaults to config or basic)
	ProfileSet     bool
	Strict         bool
	GitLog         bool
	GitLogSet      bool
	ConfigPath     string
	Version        string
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

// Run executes all configured hygiene checks against opts.Root and returns a Report.
func Run(opts Options) (*Report, error) {
	start := time.Now()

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

	cfg, err := loadConfig(root, opts.ConfigPath)
	if err != nil {
		return nil, err
	}

	profile := ProfileBasic
	if cfg.Profile != "" {
		profile = strings.ToLower(strings.TrimSpace(cfg.Profile))
	}
	if opts.ProfileSet && opts.Profile != "" {
		profile = strings.ToLower(strings.TrimSpace(opts.Profile))
	}
	if profile != ProfileBasic && profile != ProfileOSSSkill {
		return nil, fmt.Errorf("invalid profile %q: expected %q or %q", profile, ProfileBasic, ProfileOSSSkill)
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

	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relFS, err := filepath.Rel(root, p)
		if err != nil || relFS == "." {
			return nil
		}
		rel := normalizeRelPath(relFS)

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
		rep.Findings = append(rep.Findings, scanTextFile(rel, string(data), cfg, terms)...)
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

	rep.finalize(opts.Strict, time.Since(start))
	return rep, nil
}

func isLikelyBinary(data []byte) bool {
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	return bytes.IndexByte(sample, 0) >= 0
}
