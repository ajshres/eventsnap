# 0010. TDD for all work; tests by a separate agent; haiku/sonnet task sizes

- Status: Accepted
- Date: 2026-11-11

## Context

Most work is done by agents. When the agent that writes the code also writes its tests, the tests tend to describe what was built rather than what was asked for, and they pass by construction. Large tasks given to one agent drift and are hard to review.

## Decision

- **Test-first for every task and bug**, using the `/tdd` skill (`mattpocock-skills:tdd`): red, then green, one vertical slice at a time. Tests go only through seams agreed with the owner when the task is split. A bug starts with a test that reproduces it.
- **Two agents per task:**
  - `test-writer` (sonnet) writes one failing test at a time and edits test files only.
  - `implementer` makes that test pass and never edits test files. A test it believes is wrong goes back to `test-writer`.
  - Both are defined in `.claude/agents/`.
- **The main session orchestrates:** it splits work, dispatches the agents, runs the checks, reviews the change with `code-review` (where refactoring happens), and marks tasks Done.
- **Task sizes:** every task is sized `haiku` (fully specified, no design choices) or `sonnet` (choices inside an agreed interface). Bigger work, or work with an undecided interface, is split or settled first. The size is the implementer's model.
- **Exception:** docs-only tasks have no tests; they name the check that proves them.

## Consequences

- Tests come from the task's stated behaviour, not from the code, so they can disagree with it.
- More agent hand-offs per task, and the split step must record seams up front.
- The apps need a test runner first (T-031, T-033).
- Until the repo is under git (T-025), "test files unchanged by the implementer" relies on the agent instructions and the orchestrator's review; afterwards it can be checked with `git diff`.
