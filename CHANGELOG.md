# Changelog

All notable changes to `AcaiHi/designing-skills` (formerly `AcaiHi/skill-ci`) are documented in this file.

## [v1.1.0] - 2026-12-14

### Added
- **Gate 4 (`skill-structure-limits`, `skill-links`)**: absorbs structural `SKILL.md` validation into `skill-lint` (`body < 500` lines, `name <= 64`, `^[a-z0-9-]+$`, no reserved words, `description <= 1024`, no XML tags, forward-slash relative link existence, and 1-level reference depth checking while skipping fenced code blocks, `templates/`, and root docs).
- **Single-File & PII Sanitization Mode (`--file <path>`, `--pii`)**: adds `no-pii-email` (exempting `git@<host>:...` / `ssh://git@...` remotes and documentation placeholders) and `no-pii-phone` (Taiwan mobile, 1- and 2-hyphen Taiwan landlines, and international phone numbers with non-alphanumeric boundary anchors).
- **Layered `SKILL_LINT_CONFIG` Discovery**: supports upward `.skill-lint.yml` discovery in `--file` mode and merges only `banned_terms` from `SKILL_LINT_CONFIG` when `--config` is not explicitly set.
- **Converged Authoring Suite**: added root `AGENTS.md` (16 lines), rewritten cross-platform `SKILL.md` (with official References and zero legacy Python scripts), `reference/{checklist,patterns}.md`, `templates/{SKILL.template.md,AGENTS.template.md,eval.template.json}`, and `evals/{evals,eval-record}.json`.

### Changed
- Renamed repository and Go module path from `AcaiHi/skill-ci` to `AcaiHi/designing-skills` (`github.com/AcaiHi/designing-skills/src`).
- Updated `.github/workflows/skill-hygiene.yml` (`AcaiHi/designing-skills`), `ci.yml` (`--profile oss-skill --git-log --strict`), `release.yml` (`--profile oss-skill`, title `"designing-skills ${TAG}"`), bilingual READMEs, and `actflow` diagrams (`0E/0W`).

### Fixed
- **Git Worktree `.git` Pointer File Bug**: `filepath.WalkDir` and non-git binary walk now skip `.git` whether it is a directory or a `git worktree` regular file (`gitdir: ...`), eliminating `G1/no-local-abs-path` false positives while preserving commit log checks (verified with a real `git worktree add` regression test).

## [v1.0.0] - 2026-12-14

### Added
- **Zero-dependency Go 1.24 CLI (`skill-lint`)** under `src/` with `check` and `version`/`--version` subcommands, exit codes `0`/`1`/`2`, structured `--json` output, and automatic GitHub Actions `::error`/`::warning` annotations.
- **Gate 1 (Local-Only & Privacy Zero-Leak)**: `no-personal-hub`, `no-local-abs-path`, `no-private-ip`, and `no-private-skill-ref`.
- **Gate 2 (Cross-Platform `PATH` Contract)**: `no-path-boilerplate`, `no-hardcoded-engine-dir`, and `no-cross-skill-python`.
- **Gate 3 (Portfolio Quality Red Lines)**: `no-emoji`, `no-mermaid`, `no-co-authored-by`, `no-tracked-binaries`, `skill-frontmatter`, and `oss-skill-docs`.
- **Inline Allowlists & Config**: line-level `skill-lint:allow` / `skill-lint:allow:<rule-id>` directives and zero-dependency `.skill-lint.yml` configuration (`profile`, `ignore_paths`, `banned_terms`, `allow_rules`, `allow_paths`).
- **Reusable GitHub Actions Workflow (`.github/workflows/skill-hygiene.yml`)**: `workflow_call` entrypoint enabling 4-line adoption.
- **Cross-Platform CI & Release**: Ubuntu/Windows `go vet` + `go test -race -cover`, self-hygiene scanning, 4-platform stripped binaries (`windows/amd64`, `linux/amd64`, `darwin/arm64`, `darwin/amd64`), and `checksums.txt`.
- **Bilingual Documentation & Vector Diagrams**: `README.md`, `README.en.md`, `CHANGELOG.md`, and `actflow`-compiled architecture diagrams (`docs/diagrams/architecture-{zh,en}.{yaml,svg,png}`).
