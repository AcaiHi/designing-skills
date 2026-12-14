# Skill Design Patterns

## Contents
- Descriptions
- AGENTS.md Constitution
- Degrees of Freedom
- Progressive Disclosure Layouts
- Workflow and Feedback-Loop Patterns
- CLI and Script Patterns
- Anti-Patterns

## Descriptions

Good (what + when + trigger words + boundary):

```yaml
description: Parses Claude Code and Antigravity session transcripts via scan, dump, and grep primitives. Use when searching past conversations, extracting user prompts, or auditing tool calls across session logs. Not for tracking live project notes (use project-memory).
```

```yaml
description: Compiles declarative YAML workflow definitions into vector SVG and PNG UML activity diagrams using actflow. Use when drawing flowcharts, swimlane diagrams, or fork/join workflows. Not for freeform network topologies.
```

Bad:

| Description | Problem |
|---|---|
| `Helps with documents` | Vague, no triggers |
| `I can help you parse session logs` | First person |
| `You can use this to run skill-lint` | Second person |
| `Processes data` | Missing "when to use" and key terms |

Tips: include exact CLI command names (`parse-session`, `actflow`, `skill-lint`), file extensions (`.yaml`, `.md`), user phrasings in all languages they type, and boundaries with neighboring skills.

## `AGENTS.md` Constitution

Keep root `AGENTS.md` strictly between **15 and 20 lines** so both humans and review agents can verify scope boundaries at a glance:

```markdown
# AGENTS.md — <skill-name>

## Mission & Scope
- Single responsibility: <1-line core purpose>.
- Core deliverables: `<cli>` (`src/`), `SKILL.md`, bilingual docs, and `actflow` diagrams.
- Source of truth: update `src/` and `SKILL.md` together; keep `evals/eval-record.json` current.

## Non-Goals (Out of Scope)
- <Explicit boundary with neighboring skill 1>.
- <What must not bloat the core CLI or SKILL.md>.
- Move domain recipes to `examples/` or `reference/` instead of expanding `SKILL.md`.

## Engineering & Hygiene Red Lines
- Run `go vet ./...` and `go test -race -count=1 ./...` in `src/` before pushing.
- Run `skill-lint check . --profile oss-skill --git-log --strict`.
- Never push binaries or machine-local paths; keep `SKILL.md` concise and `PATH`-based.
```

## Degrees of Freedom

Narrow bridge with cliffs -> low freedom. Open field -> high freedom.

High (heuristics for review/audit):
```markdown
## Audit
1. Check `AGENTS.md` scope and non-goals
2. Review edge cases and error handling
3. Report findings with file:line and concrete fixes
```

Medium (parameterized CLI template):
```markdown
## Search Session Logs
Filter by time window and engine, adjusting flags to the target project:
```bash
parse-session scan --since 14d --engine antigravity --project <name> --json
```
```

Low (exact validation gate):
```markdown
## Pre-Push Gate
Run exactly:
```bash
skill-lint check . --profile oss-skill --git-log --strict
```
Do not disable `--strict` or `--git-log` on release branches.
```

## Progressive Disclosure Layouts

**High-level guide + reference** -- `SKILL.md` covers quick start and daily primitives; specs and edge tables link 1 level deep to `reference/dsl-spec.md` or `reference/checklist.md`.

**Core primitives + recipe index** -- for multi-scenario CLI tools:
```text
parsing-sessions/
├── SKILL.md                 # 3 CLI primitives + links to examples/
└── examples/
    ├── live-context-rescue.md
    ├── live-error-triage.md
    └── report-weekly-brief.md
```
Add a search hint when files are large: `grep -i "webhook" reference/producers.md`.

**Conditional details** -- keep the 80% default inline; link advanced internals only when needed (e.g., `For COM bridge debugging, see reference/com-notes.md`).

## Workflow and Feedback-Loop Patterns

Checklist + validation loop:
```markdown
Copy this checklist and track progress:
- [ ] 1. Edit declarative diagram YAML
- [ ] 2. Validate: `actflow check diagram.yaml --strict-uml`
- [ ] 3. Build SVG/PNG: `actflow build diagram.yaml --strict-uml`

If step 2 fails, fix warnings/errors and rerun before proceeding to step 3.
```

## CLI and Script Patterns

- **PATH contract**: invoke `skill-lint check .` directly instead of `& $CLI` or `$HOME/.claude/skills/...`.
- **Actionable errors**: return non-zero exit codes (`1` for domain failure, `2` for bad args/missing file) with clear stderr diagnostics.
- **Explicit intent**: state `"Run skill-lint check ."` (executes binary, only output consumes context) vs. `"See reference/patterns.md"` (reads documentation).
- **Zero-dependency Go CLIs**: compile single binaries under `src/` and distribute 4-platform releases (`windows/amd64`, `linux/amd64`, `darwin/arm64`, `darwin/amd64`) with `checksums.txt`.

## Anti-Patterns

- Explaining basic concepts (what YAML, Git, or JSON is)
- Offering five competing libraries instead of one default
- Backslash paths in Markdown links (`reference\guide.md`)
- Chained references deeper than 1 level (`SKILL.md -> a.md -> b.md`)
- Time-sensitive rules (`"Before August 2025 use X"`)
- Hardcoding engine dot-directories or machine-local user paths
- Embedding Emoji, Mermaid blocks, PII, or `Co-Authored-By` trailers
- Mega-skills that bundle unrelated jobs into one `SKILL.md`
