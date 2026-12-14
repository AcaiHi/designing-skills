# AGENTS.md — <repo-name>

## Mission & Scope
- Single responsibility: <concise 1-line description of what this skill or tool does>.
- Core deliverables: `<cli-name>` Go CLI (`src/`), `SKILL.md`, bilingual docs, and `actflow` vector diagrams.
- Source of truth: modify code in `src/` and behavior docs in `SKILL.md`; keep `evals/eval-record.json` current.

## Non-Goals (Out of Scope)
- <Non-goal 1: explicit boundary with neighboring skills>.
- <Non-goal 2: what must not be absorbed into core>.
- Move edge recipes or domain extensions to `examples/` or `reference/` instead of bloating `SKILL.md`.

## Engineering & Hygiene Red Lines
- Run `go vet ./...` and `go test -race -count=1 ./...` in `src/` before pushing.
- Run `skill-lint check . --profile oss-skill --git-log --strict` (zero Emoji, zero PII, zero `Co-Authored-By`).
- Never push binaries or machine-local paths; keep `SKILL.md` concise and `PATH`-based.
