# 0008. Documentation process: TASKS.md, ADRs, archive

- Status: Accepted
- Date: 2026-11-11

## Context

Several people and agents work on the repo. Docs drift when the same fact lives in several places, and stale docs mislead.

## Decision

- **One home per kind of fact:**

  | Kind of fact | Home |
  |---|---|
  | What exists | `architecture.md` |
  | Why | `docs/adr/` |
  | How to use or run | READMEs |
  | Domain terms | `GLOSSARY.md` |
  | Work | `TASKS.md` |
  | Frontend rules | `docs/design-system-architecture.md` (frozen; changed only when the owner asks) |

- **`TASKS.md`:**
  - permanent `T-NNN` IDs and area tags
  - status sections, one line per task
  - Done only after verification
  - keep the last 20 Done tasks; older ones go to `docs/archive/tasks/`
- **ADRs:**
  - small corrections are made in place
  - a changed decision gets a new self-contained ADR, and the old one moves to `docs/archive/adr/`
  - ADRs are kept current with the code
- **`docs/archive/`** holds stale history and is never read. `.claude/settings.json` denies reading it, and `CLAUDE.md` states the rule.
- **Root `CLAUDE.md`** has repo-wide rules, and each app has a scoped `CLAUDE.md`.

## Consequences

- Updating docs means editing one file, in the same change as the code.
- Anything still true must be restated in active docs before its old home is archived.
