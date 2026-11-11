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
- **The main session (Opus) orchestrates:** it plans and splits work, dispatches up to 3 agents at once on tasks that share no files, runs the checks, and marks tasks Done with one commit per task.
- **Verification:** a `verifier` agent (sonnet; opus for an opus task) checks each finished task against its requirement IDs, mockup and checks. A failed task goes back for another attempt, at most 5; then it is Blocked with the findings.
- **Task sizes:** `haiku` (fully specified, no design choices), `sonnet` (choices inside an agreed interface), or rarely `opus` (cannot be cut smaller; the reason is written down). Bigger work, or work with an undecided interface, is split or settled first. The size is the implementer's model.
- **Resumable:** each task in progress has a run log in `docs/runs/` with its step, attempt and remaining slices, so work continues from there after a pause.
- **Exception:** docs-only tasks have no tests; they name the check that proves them.

## Consequences

- Tests come from the task's stated behaviour, not from the code, so they can disagree with it.
- More agent hand-offs per task, and the split step must record seams up front.
- The apps need a test runner first (T-031, T-033).
- Until the repo is under git (T-025), "test files unchanged by the implementer" relies on the agent instructions and the orchestrator's review; afterwards it can be checked with `git diff`.
