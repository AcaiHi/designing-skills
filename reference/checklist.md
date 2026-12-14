# Skill Review Checklist

`[auto]` = enforced by `skill-lint`. All other items require engineering judgment.

## Discovery & Constitution
- [ ] [auto] `name` valid: `<= 64` chars, `^[a-z0-9-]+$`, no reserved words (`anthropic`, `claude`)
- [ ] [auto] `description` non-empty, `<= 1024` chars, no XML/HTML tags
- [ ] `description` written in third person, states what it does AND when to use it
- [ ] `description` includes literal user trigger phrases across all target languages
- [ ] Boundary with overlapping skills stated explicitly
- [ ] Root `AGENTS.md` exists, stays within 15-20 lines, and defines Scope & Non-Goals

## Content & Portability
- [ ] [auto] `SKILL.md` body `< 500` lines
- [ ] [auto] Zero hardcoded engine directories, personal paths, private IPs, or Shell `$VAR` invocation boilerplate
- [ ] [auto] Zero Emoji, zero Mermaid blocks, zero tracked binaries, zero `Co-Authored-By` trailers
- [ ] No explanations of general concepts the agent already knows
- [ ] Freedom level matches fragility of each step; one default + at most one escape hatch
- [ ] Consistent terminology (one term per concept, no time-sensitive wording)
- [ ] Multi-step workflows include a numbered sequence or copyable checklist + validation loop

## Structure & Links
- [ ] [auto] All relative links in `SKILL.md` use `/` and resolve to existing files inside skill root
- [ ] [auto] Linked reference `.md` files are 1 level deep from `SKILL.md` (no `A -> B -> C` chains)
- [ ] Supporting `.md` files `> 100` lines begin with a table of contents
- [ ] Execute-vs-read intent is explicit for every bundled script or CLI command
- [ ] Reusable CLIs live in `src/` (Go, `PATH`-based) rather than cross-folder scripts

## Privacy & Sanitizing (`--pii` / OSS Portfolio)
- [ ] [auto] `--pii` passes (`no-pii-email`, `no-pii-phone`, `.skill-lint.yml` + `SKILL_LINT_CONFIG` `banned_terms`)
- [ ] [auto] `--profile oss-skill` deliverables present (`README.md`, `README.en.md`, `CHANGELOG.md`, `LICENSE`, `docs/diagrams/architecture-{zh,en}.png`)

## Testing & Fresh Eval
- [ ] Unit tests (`go test -race`) and benchmarks pass in `src/` when CLI code exists
- [ ] 3+ evaluation scenarios exist and were executed in an isolated fresh-context agent
- [ ] Baseline vs. candidate behavior compared and recorded in `evals/eval-record.json`
