# designing-skills: Agent Skill Authoring Standards & Automated Hygiene CI

[![CI](https://github.com/AcaiHi/designing-skills/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/designing-skills/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/designing-skills)](https://github.com/AcaiHi/designing-skills/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

[繁體中文](README.md) | **English**

Maintaining open-source Agent Skill repositories often fails when authoring guidance and CI enforcement drift apart: developer machine paths, personal hub references, private or Tailscale IPs, unreleased tool names, broken relative links, Emoji, or AI attribution commit trailers slip into public commits, while Issue and Draft PR bodies need reliable pre-flight PII sanitization before leaving the workstation.

`designing-skills` (formerly `AcaiHi/skill-ci`) unifies **Skill authoring standards (`SKILL.md` + 15-20 line `AGENTS.md` constitution)**, a **zero-dependency Go 1.24 CLI (`skill-lint`)**, and a **reusable GitHub Actions workflow (`skill-hygiene.yml@v1`)** in one repository. Any skill repo adopts all four hygiene gates in `.github/workflows/ci.yml` with 4 lines of `uses:`, sharing the exact same rules locally and in CI.

**Contents**: [Quick Start (4-Line CI Integration)](#quick-start-4-line-ci-integration) · [Architecture](#architecture) · [Four Hygiene Gates](#four-hygiene-gates) · [Single-File PII Mode & Layered Config](#single-file-pii-mode--layered-config) · [Skill & AGENTS.md Authoring Standards](#skill--agentsmd-authoring-standards) · [CLI Usage & Exit Codes](#cli-usage--exit-codes) · [Verification & Benchmarks](#verification--benchmarks) · [Changelog](CHANGELOG.md)

---

## Quick Start (4-Line CI Integration)

Add a single reusable job to `.github/workflows/ci.yml` in any open-source skill repository:

```yaml
  hygiene:
    uses: AcaiHi/designing-skills/.github/workflows/skill-hygiene.yml@v1
    with:
      profile: oss-skill
```

### Reusable Workflow Inputs (`with:`)

| Input | Type | Default | Description |
|---|---|---|---|
| `profile` | string | `oss-skill` | Rule profile: `basic` (core hygiene + Gate 4) or `oss-skill` (adds bilingual docs and diagrams) |
| `strict` | boolean | `true` | Promote warnings to errors and fail CI |
| `check_git_log` | boolean | `true` | Scan full commit history (`fetch-depth: 0`) for `Co-Authored-By` / AI attribution |
| `go_version` | string | `1.24` | Go toolchain version used to compile `skill-lint` |
| `skill_lint_ref` | string | `v1` | Tag, branch, or SHA of `AcaiHi/designing-skills` to build |
| `config_path` | string | `""` | Optional custom `.skill-lint.yml` path (auto-discovered at repo root if empty) |
| `target_dir` | string | `.` | Target directory relative to repository root |

---

## Architecture

![designing-skills Portable Agent Skill Authoring and Hygiene Architecture](docs/diagrams/architecture-en.png)

> Architecture diagram compiled from declarative YAML using the native Go tool `actflow` ([Vector SVG](docs/diagrams/architecture-en.svg) · [YAML Source](docs/diagrams/architecture-en.yaml)).

---

## Four Hygiene Gates

### Gate 1: Local-Only, Privacy Zero-Leak & `--pii` Sanitization (Error)

| Rule ID | Scope | Enforcement & Safe Boundaries |
|---|---|---|
| `no-personal-hub` | All text files | Blocks references to personal central skill hubs so public repos never assume a private directory layout |
| `no-local-abs-path` | All text files | Blocks real machine absolute paths (`C:\Users\<real>`, `/Users/<real>`, `/mnt/<drive>/Users/<real>`, and personal drive roots); skips `.git/` dirs and `git worktree` `.git` pointer files; allows `<user>`, `<your-name>`, `/path/to/`, `t.TempDir()`, and HTTP URLs |
| `no-private-ip` | All text files | Blocks private/sensitive IP ranges (Tailscale/CGNAT `100.64.x.x`–`100.127.x.x`, `163.18.x.x`, `192.168.x.x`, `10.x.x.x`); explicitly allows `127.0.0.1`, `0.0.0.0`, and RFC 5737 documentation ranges |
| `no-private-skill-ref` | All text files | Blocks unreleased private skill names and internal terms (extensible via `.skill-lint.yml` and `SKILL_LINT_CONFIG` `banned_terms`) |
| `no-pii-email` | When `--pii` is enabled | Blocks real email addresses while exempting SSH git remotes (`git@<host>:<owner>/<repo>.git`, `ssh://git@...`), `@example.com` / `@example.org` / `@example.net`, `user@localhost`, and `*.noreply.github.com` |
| `no-pii-phone` | When `--pii` is enabled | Blocks Taiwan mobile (`09xx-xxx-xxx`), Taiwan landline (single-hyphen `02-xxxxxxxx` and two-hyphen `02-xxxx-xxxx`), and international phone numbers (`+886-...`, `+1-...`) with non-alphanumeric boundary anchors to avoid false positives on SHAs, SemVer, dates, or Issue IDs |

### Gate 2: Cross-Platform `PATH` Contract (Error)

| Rule ID | Scope | Enforcement & Safe Boundaries |
|---|---|---|
| `no-path-boilerplate` | `SKILL.md` | Blocks PowerShell variable-invocation boilerplate (`& $EXE`, `& $CLI`) and hardcoded skill install lookups in `SKILL.md`; enforces direct CLI invocation via `PATH` |
| `no-hardcoded-engine-dir` | Non-test `*.go` | Flags hardcoded agent engine dot-directories in production Go code; intentional adapters must opt in explicitly with `// skill-lint:allow:no-hardcoded-engine-dir` |
| `no-cross-skill-python` | Non-test `*.go` | Blocks Go source from calling legacy cross-skill Python scripts across folders; encourages standalone CLI tools on `PATH` |

### Gate 3: Portfolio Quality Red Lines (Error)

| Rule ID | Scope | Enforcement & Safe Boundaries |
|---|---|---|
| `no-emoji` | All text files | Zero Emoji across text files using precise Unicode Emoji ranges without false positives on CJK text, arrows (`→`), box drawing (`├─`), or mathematical symbols (`≤ ± ∑`) |
| `no-mermaid` | `*.md` | Blocks fenced Mermaid blocks in Markdown in favor of compiled vector SVG/PNG diagrams |
| `no-co-authored-by` | Git log | Scans git commit messages (auto-enabled in git repos and `git worktree` checkouts, or via `--git-log`) for `Co-Authored-By:` and AI attribution markers |
| `no-tracked-binaries` | Git tracked files | Blocks tracked `.exe`, `.dll`, `.so`, `.dylib`, `.pyc`, and `__pycache__/` (falls back to directory walk excluding `.git` and `bin/` outside git repos) |
| `skill-frontmatter` | `SKILL.md` | Validates that `SKILL.md` begins with valid YAML frontmatter containing non-empty `name` and `description` |
| `oss-skill-docs` | Repo root | Active only under `--profile oss-skill`: verifies non-empty `README.md`, `README.en.md`, `CHANGELOG.md`, `LICENSE`, `docs/diagrams/architecture-zh.png`, and `docs/diagrams/architecture-en.png` |

### Gate 4: Skill Structure & Link Depth (Error)

Active automatically whenever `SKILL.md` exists in the scanned directory:

| Rule ID | Scope | Enforcement & Safe Boundaries |
|---|---|---|
| `skill-structure-limits` | `SKILL.md` | Enforces (1) `SKILL.md` body line count `< 500`; (2) `name <= 64` chars, `^[a-z0-9-]+$`, no reserved words (`anthropic`, `claude`), without requiring `name == folder_name`; (3) `description <= 1024` chars with zero XML/HTML tags |
| `skill-links` | `SKILL.md` & 1st-level `.md` | (1) Every relative Markdown link in `SKILL.md` must use `/` (not `\`) and resolve to an existing file/directory inside skill root (skipping fenced code blocks, inline code spans, and `templates/`); (2) non-root `.md` files linked directly from `SKILL.md` must not chain to another non-first-level `.md` file (`A -> B -> C` nested reference; excludes `README.md`, `README.en.md`, `CHANGELOG.md`, `templates/`, and fenced code blocks) |

---

## Single-File PII Mode & Layered Config

### `.skill-lint.yml` Discovery & `SKILL_LINT_CONFIG` Overlay

1. **Explicit `--config <path>`**: loads that single config file exclusively (ignores auto-discovered `.skill-lint.yml` and `SKILL_LINT_CONFIG`); exits `2` if missing or malformed.
2. **Default discovery (when `--config` is empty)**:
   - Directory mode: loads `<root>/.skill-lint.yml` if present, otherwise uses empty defaults.
   - `--file <path>` mode: walks upward from the file's directory looking for `.skill-lint.yml`, stopping at the git root or filesystem root.
3. **Private `banned_terms` overlay (`SKILL_LINT_CONFIG`)**: when `--config` is empty and `SKILL_LINT_CONFIG` is set, validates that config file (exit `2` on error) and merges **only its `banned_terms`** onto the loaded config without altering repo `profile`, `ignore_paths`, `allow_rules`, or `allow_paths`. CI never sets `SKILL_LINT_CONFIG`, keeping CI deterministic.

### Optional `.skill-lint.yml` Example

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

## Skill & `AGENTS.md` Authoring Standards

- **[SKILL.md](SKILL.md)**: cross-platform authoring manual covering scope definition, eval-first design, frontmatter, `PATH`-based CLI contracts, progressive disclosure, `skill-lint` verification, and fresh-context evaluation.
- **[AGENTS.md](AGENTS.md)** (and [templates/AGENTS.template.md](templates/AGENTS.template.md)): a concise **15-20 line** repository constitution defining `Mission & Scope`, `Non-Goals (Out of Scope)`, and `Engineering & Hygiene Red Lines` so contributors and automated review gates preserve focus without scope creep.
- **[reference/checklist.md](reference/checklist.md)** and **[reference/patterns.md](reference/patterns.md)**: automated vs. manual review checklists, description phrasing, degrees of freedom, and progressive disclosure patterns.

---

## CLI Usage & Exit Codes

### Install or Build from Source

Download a prebuilt binary from [GitHub Releases](https://github.com/AcaiHi/designing-skills/releases) and place it on `PATH`, or compile directly:

```bash
cd src
go build -ldflags "-s -w -X main.version=v1.1.0" -o ../bin/skill-lint .
```

### Common Commands

```bash
# Print version
skill-lint --version

# Check an open-source skill repository (all 4 gates + strict mode + git history)
skill-lint check . --profile oss-skill --git-log --strict

# Sanitize a single draft file before publishing an Issue or Draft PR
skill-lint check --file draft.md --pii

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
| `2` | CLI argument error, invalid `.skill-lint.yml` / `SKILL_LINT_CONFIG`, or unreadable target |

---

## Verification & Benchmarks

### Race-Detected Tests & Coverage (`go test -race -cover`)

All tests run in isolated `t.TempDir()` sandboxes and real temporary `git init` / `git worktree add` repositories without external network dependencies:

| Module | Coverage Scope | `-race` Status | Statement Coverage |
|---|---|---|---|
| `src/` (zero external deps, Go 1.24) | 26 top-level unit & integration tests (Gate 1–4 boundaries, `--file`/`--pii` & `SKILL_LINT_CONFIG` layering, `git worktree` `.git` pointer regression test, Unicode Emoji precision, GHA annotations) | PASS | **86.9%** |

### Go Micro-Benchmarks & Binary Footprint

Measured on Intel Core i7-14700F, Windows amd64, Go 1.24 (`go test -run=NONE -bench=Benchmark -benchmem -count=3 .` in `src/`):

| Benchmark / Artifact | Workload | Measured Mean | Memory / Notes |
|---|---|---|---|
| `BenchmarkFindEmojiRune` | CJK + arrows + math line scan | **0.48 us/op** | `0 B/op` (0 allocs) |
| `BenchmarkScanTextFile` | 200-line `SKILL.md` across gates | **4.53 ms/op** | `68 KB/op` (403 allocs) |
| `BenchmarkScanTextFilePII` | 100-line draft `--file --pii` scan | **6.94 ms/op** | `29 KB/op` (301 allocs) |
| `BenchmarkRunRepo50Files` | 50-file full `oss-skill` repository check | **45.4 ms/op** | `388 KB/op` (3,029 allocs) |
| `skill-lint` (`-ldflags "-s -w"`) | Cross-platform binaries (Windows / Linux / macOS arm64 / macOS amd64) | **2.47 / 2.35 / 2.30 / 2.35 MB** | Zero external dependencies (stdlib only) |

---

## License

Licensed under the [MIT License](LICENSE).
