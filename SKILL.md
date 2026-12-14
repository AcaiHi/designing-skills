---
name: designing-skills
description: Designs, writes, and audits cross-platform Agent Skills (SKILL.md, 15-20 line AGENTS.md, reference/, templates/) and enforces privacy, PATH portability, portfolio docs, and skill structure via the zero-dependency Go skill-lint CLI and skill-hygiene.yml@v1 CI workflow. Use when creating a new skill, authoring AGENTS.md, auditing or refactoring an existing skill, sanitizing drafts with --pii, or when the user asks "這個 skill 寫得好嗎", "幫我設計一個 skill", or "skill best practice". Not for live bug workarounds or PR submission (use troubleshooting-skills), nor for nightly multi-repo evolution (use dreaming-skills).
---

# Designing Skills

This manual merges Agent Skill authoring standards with automated CI enforcement (`skill-lint`). Assume `skill-lint` is installed on `PATH`; see [README.md](README.md) for installation or reusable GitHub Actions setup.

Copy this checklist to track progress:

```text
Skill design progress:
- [ ] 1. Scope & AGENTS.md: single responsibility confirmed; 15-20 line AGENTS.md drafted
- [ ] 2. Evals first: 3+ baseline scenarios written (templates/eval.template.json)
- [ ] 3. Frontmatter: name + third-person trigger description drafted
- [ ] 4. Body: concise SKILL.md written using PATH-based CLI contracts
- [ ] 5. Progressive disclosure: details split into 1-level reference/ or examples/
- [ ] 6. Lint: skill-lint check <dir> --profile oss-skill --strict passes with 0 errors
- [ ] 7. Fresh Eval: run evals in an isolated fresh-context agent, archive eval-record.json
```

## 1. Scope and `AGENTS.md`

- **One skill, one job**: if two triggers are unrelated, split them into separate skills and state boundaries in both descriptions.
- **Check existing skills first**: inspect active skills in the workspace before creating a new one; avoid competing triggers.
- **Draft `AGENTS.md` (15-20 lines)**: start from [templates/AGENTS.template.md](templates/AGENTS.template.md) with `Mission & Scope`, `Non-Goals (Out of Scope)`, and `Engineering & Hygiene Red Lines`. Keep it strictly between 15 and 20 lines so downstream review gates have clear boundaries.

## 2. Evaluations First

Before writing instructions, write at least 3 scenarios that a fresh agent **without** the skill would get wrong (use [templates/eval.template.json](templates/eval.template.json)). Every section in `SKILL.md` must close an observed gap. If no gap exists, do not create the skill.

## 3. Frontmatter

- `name`: `<= 64` chars, lowercase `[a-z0-9-]+`, no reserved words (`anthropic`, `claude`). Prefer gerund verb-noun names (`parsing-sessions`, `designing-skills`); avoid vague names (`helper`, `utils`, `tools`).
- `description`: `<= 1024` chars, **third person**, no XML/HTML tags. State **what it does + when to use it**, include literal user trigger phrases across all languages users type, relevant file extensions/CLI names, and explicit boundaries with neighboring skills.

For good vs. bad examples, see [reference/patterns.md](reference/patterns.md).

## 4. Body & Cross-Platform `PATH` Contract

- **Assume the agent is capable**: omit generic tutorials on JSON, Git, or Go; record only tool-specific flags, gotchas, and contracts.
- **Invoke CLIs via `PATH`**: write `my-cli check .` directly. Never embed personal engine directories, machine-local absolute paths, or PowerShell variable-invocation boilerplate.
- **Choose freedom per step**: high freedom (bullet heuristics) for reviews, medium freedom (parameterized command templates) for standard tasks, low freedom (exact command without extra flags) for fragile or destructive steps.
- **One default + one escape hatch**: avoid presenting five equivalent libraries or tools.
- **Validation loops**: for quality-critical workflows, require `validate -> fix -> rerun` before finalizing.
- **Start from** [templates/SKILL.template.md](templates/SKILL.template.md).

## 5. Progressive Disclosure

- Keep `SKILL.md` body `< 500` lines (target ~100 lines).
- Link supporting files **directly from `SKILL.md`** at 1-level depth using forward slashes (`/`). Never chain `A -> B -> C` across non-root `.md` files.
- Supporting `.md` files `> 100` lines should start with a table of contents.
- For reusable logic or heavy automation, compile a standalone zero-dependency Go CLI on `PATH` instead of cross-folder scripts. Keep scripts self-contained with explicit error messages and non-zero exit codes, and state clearly whether to **run** or **read** each file.
- Never store credentials, PII, private IPs, or personal paths in any skill file.

## 6. Automated Lint (`skill-lint`)

Run `skill-lint` directly from `PATH`:

```bash
# Basic skill hygiene + Gate 4 structure check
skill-lint check <skill-dir> --strict

# Full open-source skill portfolio check (bilingual README, CHANGELOG, LICENSE, actflow PNGs, git log)
skill-lint check <skill-dir> --profile oss-skill --git-log --strict

# Single-file draft PII sanitization check (emails, phones, banned_terms)
skill-lint check --file <draft.md> --pii
```

Fix every error until exit code is `0`, then review manual judgment items in [reference/checklist.md](reference/checklist.md).

## 7. Fresh Eval and Iteration

- Run each scenario in a **fresh, isolated agent context** (no prior conversation history) with only the target skill loaded.
- Observe actual behavior: did it trigger? Which files did it open? Did it guess flags or skip steps?
  - Failed to trigger -> refine `description` keywords and boundary clauses.
  - Always reads a reference file -> promote key rules into `SKILL.md`.
  - Ignores a file -> improve signposting or delete dead docs.
  - Ignores a rule -> move it higher, add it to the checklist, or enforce it in `skill-lint`.
- Archive before/after evidence in `evals/eval-record.json`.

## Auditing an Existing Skill

1. Run `skill-lint check <skill-dir> --profile oss-skill --strict` (or `--profile basic` for local/non-OSS skills).
2. Check root `AGENTS.md` length (15-20 lines) and non-goal clarity.
3. Walk [reference/checklist.md](reference/checklist.md) and report findings as `severity - file:line - problem - concrete fix`, highest severity first.

## References

- [Agent Skills Specification](https://agentskills.io/specification)
- [Skill Authoring Best Practices](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices)
- [AGENTS.md Specification](https://agents.md/)
