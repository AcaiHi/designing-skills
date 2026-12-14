# skill-ci: Portable Hygiene & Quality CI for Open-Source Agent Skills

[![CI](https://github.com/AcaiHi/skill-ci/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/skill-ci/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/skill-ci)](https://github.com/AcaiHi/skill-ci/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

[繁體中文](README.md) | **English**

Open-source Agent Skill repositories frequently accumulate subtle machine-local assumptions over time: developer absolute paths, personal central hub directory names, private or Tailscale IP addresses, references to unreleased private tools, platform-specific PowerShell invocation boilerplate, hardcoded agent engine directories, tracked binaries, Emoji, or AI attribution commit trailers.

`skill-ci` eliminates those leaks with a **zero-dependency Go 1.24 CLI (`skill-lint`)** and a **reusable GitHub Actions workflow (`skill-hygiene.yml`)**. Any skill repository can adopt the full three-gate hygiene suite by adding 4 lines to `.github/workflows/ci.yml`, sharing the exact same rule engine locally and in CI with inline `::error` PR annotations.

**Contents**: [Quick Start (4-Line CI Integration)](#quick-start-4-line-ci-integration) · [Architecture](#architecture) · [Three Hygiene Gates](#three-hygiene-gates) · [Inline Allowlists & Config](#inline-allowlists--config) · [CLI Usage & Exit Codes](#cli-usage--exit-codes) · [Verification & Benchmarks](#verification--benchmarks) · [Changelog](CHANGELOG.md)

---

## Quick Start (4-Line CI Integration)

Add a single reusable job to `.github/workflows/ci.yml` in any open-source skill repository:

```yaml
  hygiene:
    uses: AcaiHi/skill-ci/.github/workflows/skill-hygiene.yml@v1
    with:
      profile: oss-skill
```

### Reusable Workflow Inputs (`with:`)

| Input | Type | Default | Description |
|---|---|---|---|
| `profile` | string | `oss-skill` | Rule profile: `basic` (core hygiene) or `oss-skill` (adds required bilingual docs and diagrams) |
| `strict` | boolean | `true` | Promote warnings to errors and fail CI |
| `check_git_log` | boolean | `true` | Scan full commit history (`fetch-depth: 0`) for `Co-Authored-By` / AI attribution |
| `go_version` | string | `1.24` | Go toolchain version used to compile `skill-lint` |
| `skill_lint_ref` | string | `v1` | Tag, branch, or SHA of `AcaiHi/skill-ci` to build |
| `config_path` | string | `""` | Optional custom `.skill-lint.yml` path (auto-discovered at repo root if empty) |
| `target_dir` | string | `.` | Target directory relative to repository root |

---

## Architecture

![skill-ci Portable Agent Skill Hygiene Architecture](docs/diagrams/architecture-en.png)

> Architecture diagram compiled from declarative YAML using the native Go tool `actflow` ([Vector SVG](docs/diagrams/architecture-en.svg) · [YAML Source](docs/diagrams/architecture-en.yaml)).

---

## Three Hygiene Gates

### Gate 1: Local-Only & Privacy Zero-Leak (Error)

| Rule ID | Scope | Enforcement & Safe Boundaries |
|---|---|---|
| `no-personal-hub` | All text files | Blocks references to personal central skill hubs so public repos never assume a private directory layout |
| `no-local-abs-path` | All text files | Blocks real machine absolute paths (`C:\Users\<real>`, `/Users/<real>`, `/mnt/<drive>/Users/<real>`, and personal drive project roots); allows `<user>`, `<your-name>`, `/path/to/`, `t.TempDir()`, and HTTP URLs |
| `no-private-ip` | All text files | Blocks private/sensitive IP ranges (Tailscale/CGNAT `100.64.x.x`–`100.127.x.x`, `163.18.x.x`, `192.168.x.x`, `10.x.x.x`); explicitly allows `127.0.0.1`, `0.0.0.0`, and RFC 5737 documentation ranges (`192.0.2.x`, `198.51.100.x`, `203.0.113.x`) |
| `no-private-skill-ref` | All text files | Blocks unreleased private skill names and internal project terms (built-in default list extensible via `banned_terms` in `.skill-lint.yml`) |

### Gate 2: Cross-Platform `PATH` Contract (Error)

| Rule ID | Scope | Enforcement & Safe Boundaries |
|---|---|---|
| `no-path-boilerplate` | `SKILL.md` | Blocks PowerShell variable-invocation boilerplate (`& $EXE`, `& $CLI`, etc.) and hardcoded skill install lookups in `SKILL.md`; enforces direct CLI invocation via `PATH` |
| `no-hardcoded-engine-dir` | Non-test `*.go` | Flags hardcoded agent engine dot-directories in production Go code; intentional adapters must opt in explicitly with `// skill-lint:allow:no-hardcoded-engine-dir` |
| `no-cross-skill-python` | Non-test `*.go` | Blocks Go source from calling legacy cross-skill Python scripts across folders; encourages standalone CLI tools on `PATH` |

### Gate 3: Portfolio Quality Red Lines (Error)

| Rule ID | Scope | Enforcement & Safe Boundaries |
|---|---|---|
| `no-emoji` | All text files | Zero Emoji across text files using precise Unicode Emoji ranges without false positives on CJK text, arrows (`→`), box drawing (`├─`), or mathematical symbols (`≤ ± ∑`) |
| `no-mermaid` | `*.md` | Blocks fenced Mermaid blocks in Markdown in favor of compiled vector SVG/PNG diagrams |
| `no-co-authored-by` | Git log | Scans git commit messages (auto-enabled in git repos or via `--git-log`) for `Co-Authored-By:` and AI attribution markers |
| `no-tracked-binaries` | Git tracked files | Blocks tracked `.exe`, `.dll`, `.so`, `.dylib`, `.pyc`, and `__pycache__/` (falls back to directory walk excluding `.git/` and `bin/` outside git repos) |
| `skill-frontmatter` | `SKILL.md` | Validates that `SKILL.md` begins with valid YAML frontmatter containing non-empty `name` and `description` (never flags `README.md` or `CHANGELOG.md`) |
| `oss-skill-docs` | Repo root | Active only under `--profile oss-skill`: verifies non-empty `README.md`, `README.en.md`, `CHANGELOG.md`, `LICENSE`, `docs/diagrams/architecture-zh.png`, and `docs/diagrams/architecture-en.png` |

---

## Inline Allowlists & Config

### Inline Allowlist Directives

Any line can explicitly allow specific rule(s) or all line-level rules using any comment syntax:

```go
// Allow a single rule
dir := filepath.Join(home, ".claude", "skills") // skill-lint:allow:no-hardcoded-engine-dir

// Allow multiple rules (comma-separated)
// skill-lint:allow:no-personal-hub,no-hardcoded-engine-dir

// Allow all line-level rules on this line
// skill-lint:allow
```

### Optional `.skill-lint.yml`

Place at the repository root (or pass `--config <path>`):

```yaml
profile: oss-skill
ignore_paths:
  - testdata/
  - "*.generated.md"
banned_terms:
  - internal-codename
allow_rules:
  - no-private-ip
allow_paths:
  no-hardcoded-engine-dir:
    - src/adapter.go
```

---

## CLI Usage & Exit Codes

### Install or Build from Source

Download a prebuilt binary from [GitHub Releases](https://github.com/AcaiHi/skill-ci/releases) and place it on `PATH`, or compile directly:

```bash
cd src
go build -ldflags "-s -w -X main.version=v1.0.0" -o ../bin/skill-lint .
```

### Common Commands

```bash
# Print version
skill-lint --version

# Check a standard repository (default basic profile; auto git-log in git repos)
skill-lint check .

# Check an open-source skill repository (all three gates + strict mode)
skill-lint check . --profile oss-skill --git-log --strict

# Emit structured JSON report
skill-lint check . --profile oss-skill --json

# Preview GitHub Actions PR inline annotations locally
skill-lint check . --profile basic --github-annotations
```

### Exit Codes

| Code | Meaning |
|---|---|
| `0` | Zero errors (warnings allowed unless `--strict` is enabled) |
| `1` | One or more errors found (or warnings under `--strict`) |
| `2` | CLI argument error, invalid `.skill-lint.yml`, or invalid target directory |

---

## Verification & Benchmarks

### Race-Detected Tests & Coverage (`go test -race -cover`)

All tests run in isolated `t.TempDir()` sandboxes and temporary local git repositories without external network dependencies:

| Module | Coverage Scope | `-race` Status | Statement Coverage |
|---|---|---|---|
| `src/` (zero external deps, Go 1.24) | 17 top-level unit & integration tests (Gate 1–3 positive/negative boundaries, Unicode Emoji precision, YAML parser, git history & tracked binaries, CLI exit codes & GHA annotations) | PASS | **87.3%** |

### Go Micro-Benchmarks & Binary Footprint

Measured on Intel Core i7-14700F, Windows amd64, Go 1.24 (`go test -run=NONE -bench=Benchmark -benchmem -count=3 .` in `src/`):

| Benchmark / Artifact | Workload | Measured Result | Memory / Notes |
|---|---|---|---|
| `BenchmarkFindEmojiRune` | CJK + arrows + math line scan | **0.48 us/op** (mean) | `0 B/op` (0 allocs) |
| `BenchmarkScanTextFile` | 200-line `SKILL.md` across all 3 gates | **4.71 ms/op** (mean) | `68 KB/op` (403 allocs) |
| `BenchmarkRunRepo50Files` | 50-file full `oss-skill` repository check | **46.8 ms/op** (mean) | `391 KB/op` (3,024 allocs) |
| `skill-lint` (`-ldflags "-s -w"`) | Cross-platform binaries (Windows / Linux / macOS arm64 / macOS amd64) | **2.41 / 2.29 / 2.26 / 2.29 MB** | Zero external dependencies (stdlib only) |

---

## License

Licensed under the [MIT License](LICENSE).
