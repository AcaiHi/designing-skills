# Changelog

All notable changes to `AcaiHi/skill-ci` are documented in this file.

## [v1.0.0] - 2026-12-14

### Added
- **Zero-dependency Go 1.24 CLI (`skill-lint`)** under `src/` with `check` and `version`/`--version` subcommands, exit codes `0`/`1`/`2`, structured `--json` output, and automatic GitHub Actions `::error`/`::warning` annotations.
- **Gate 1 (Local-Only & Privacy Zero-Leak)**: `no-personal-hub`, `no-local-abs-path`, `no-private-ip`, and `no-private-skill-ref`.
- **Gate 2 (Cross-Platform `PATH` Contract)**: `no-path-boilerplate`, `no-hardcoded-engine-dir`, and `no-cross-skill-python`.
- **Gate 3 (Portfolio Quality Red Lines)**: `no-emoji`, `no-mermaid`, `no-co-authored-by`, `no-tracked-binaries`, `skill-frontmatter`, and `oss-skill-docs`.
- **Inline Allowlists & Config**: line-level `skill-lint:allow` / `skill-lint:allow:<rule-id>` directives and zero-dependency `.skill-lint.yml` configuration (`profile`, `ignore_paths`, `banned_terms`, `allow_rules`, `allow_paths`).
- **Reusable GitHub Actions Workflow (`.github/workflows/skill-hygiene.yml`)**: `workflow_call` entrypoint enabling 4-line adoption via `uses: AcaiHi/skill-ci/.github/workflows/skill-hygiene.yml@v1`.
- **Cross-Platform CI & Release**: Ubuntu/Windows `go vet` + `go test -race -cover` (87.3% statement coverage), self-hygiene scanning, 4-platform stripped binaries (`windows/amd64`, `linux/amd64`, `darwin/arm64`, `darwin/amd64`), and `checksums.txt`.
- **Bilingual Documentation & Vector Diagrams**: `README.md`, `README.en.md`, `CHANGELOG.md`, and `actflow`-compiled architecture diagrams (`docs/diagrams/architecture-{zh,en}.{yaml,svg,png}`).
