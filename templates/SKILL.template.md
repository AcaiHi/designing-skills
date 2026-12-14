---
name: doing-something
description: <Verb>s <object> via <cli-or-method>. Use when <situation>, when the user says "<phrase>", "<中文觸發詞>", or works with <.ext> files. Not for <neighboring job> (use <other-skill>).
---

# <Skill Title>

Assume `<cli-name>` is installed on `PATH`; see [README.md](README.md) for installation.

## Quick Start

```bash
<cli-name> <subcommand> <args>
```

## Workflow

Copy this checklist and track progress:

```text
- [ ] 1. <step>
- [ ] 2. <step>
- [ ] 3. Validate: skill-lint check . --profile oss-skill --strict
- [ ] 4. <finalize>
```

**1. <step>** -- <only project-specific facts the agent would not know>

**3. Validate** -- Run `skill-lint check . --profile oss-skill --strict`. Fix every finding and rerun before proceeding.

## Rules

- <project-specific constraint, stated once, one term per concept>

## References

- **<Topic A>**: see [reference/a.md](reference/a.md)
- **<Topic B>**: see [reference/b.md](reference/b.md)
