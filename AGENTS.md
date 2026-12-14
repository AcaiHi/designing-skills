# AGENTS.md — designing-skills

## Mission & Scope
- Single responsibility: converge Agent Skill authoring standards (`SKILL.md`, `AGENTS.md`) with automated `skill-lint` CI gates.
- Core deliverables: `skill-lint` Go CLI (`src/`), `SKILL.md`, `reference/`, `templates/`, `skill-hygiene.yml@v1`, and bilingual docs.
- Source of truth: update rules in `src/` alongside authoring guidance in `SKILL.md`; keep `evals/eval-record.json` current.

## Non-Goals (Out of Scope)
- Do not handle live field troubleshooting worktrees or Issue/Draft PR submission (use `troubleshooting-skills`).
- Do not run nightly evolution, multi-repo session mining, or automated PR merges (use `dreaming-skills`).
- Move detailed checklists and authoring patterns to `reference/` or `templates/` instead of bloating `SKILL.md`.

## Engineering & Hygiene Red Lines
- Run `go vet ./...` and `go test -race -count=1 ./...` in `src/` before pushing.
- Run `skill-lint check . --profile oss-skill --git-log --strict` (zero Emoji, zero PII, zero `Co-Authored-By`).
- Never push binaries or machine-local paths; keep `SKILL.md` concise and `PATH`-based.
