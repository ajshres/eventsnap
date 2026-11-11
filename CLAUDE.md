# EventSnap

Monorepo for EventSnap: hosts create an event, and guests scan a QR code and upload photos from their phones.

## Projects

Every piece of work belongs to exactly one project. Each project has an area tag (used in `TASKS.md`) and its own `CLAUDE.md` with the detailed rules.

| Project | Tag | Owns | Hands to another project |
|---|---|---|---|
| `apps/design-system` | `[ds]` | Everything visual: tokens, atoms, molecules, organisms, templates (incl. print layouts P1–P4, venue screen G9, QR renderer), stories, tests. Takes data and text as props; knows nothing about the API or routes. | Data fetching, routing, translations, page composition → the apps |
| `apps/client` | `[client]` | Host pages C1–C7 (one page per route), composed from design-system parts; host-side queries and mutations in `src/api/`; layout-only CSS Modules; English text keys. | Any missing or wrong visual part → `[ds]`. Any new endpoint → `[api]` |
| `apps/guest` | `[guest]` | Guest pages G1–G8 and the route that shows G9; the upload flow (presign → storage → confirm) in `src/api/`; English and Nepali text keys. | Same as client |
| `apps/api-client` (planned, T-011) | `[api-client]` | `@eventsnap/api-client`: types and fetch functions generated from `services/api/openapi.yaml`. Generated code only. | Any contract change → the spec, under `[api]` |
| `services/api` | `[api]` | `openapi.yaml` (the contract, written first), Go deep modules in `internal/` (`uploads`, `events`, `notify`), the HTTP adapter, storage keys, limits and rules (sizes, PINs, open/closed, retention). | Nothing visual, ever |
| infra (`docker-compose.yml`, `infra/`, `Makefile`, CI) | `[infra]` | Local stack, build and deploy plumbing. | — |
| docs (`architecture.md`, `docs/adr/`, `GLOSSARY.md`, READMEs) | `[docs]` | Written records (see below). | — |

`eventsnap-mockups/` is input, never a project: open `index.html` there for the screen list. Nothing is built in it.

### Screens to projects

| Screens | Mockup files | Page lives in | Visual parts come from |
|---|---|---|---|
| C1–C7 | `client-sign-in`, `dashboard`, `create-event`, `event-page`, `print-qr`, `limit-reached`, `live-settings` | `apps/client` | design system |
| G1–G7 | `guest-landing`, `guest-pin`, `guest-upload`, `guest-progress`, `guest-thanks`, `guest-limit`, `guest-closed` | `apps/guest` | design system (`PhoneLayout`) |
| G8 | `live-moderator` | `apps/guest` | design system |
| G9 | `live-display` | `apps/guest` route | design-system template |
| P1–P4 | `print-card`, `print-sign`, `print-stickers`, `print-card-ne` | shown by C5 in `apps/client` | design-system templates |
| QR | `qr-sample` | — | design-system QR renderer |

### Splitting work into tasks

When a request arrives as a mockup, a screen code or a prompt, split it before building anything:

1. **Name the screens** it touches, using the table above. A prompt with no mockup still maps to screens or to an API rule; if it maps to neither, ask.
2. **List the pieces per screen:** visual parts (compare the mockup against Storybook and `apps/design-system/src`), endpoints and rules, the page itself, and text keys.
3. **Assign each piece to its owning project** with the Projects table. A piece that seems to fit two projects belongs to the one that owns it in the "Owns" column; the other side gets only the hand-off.
4. **Cut each piece into tasks sized for one agent**, one project each (sizes below). A piece too big for `sonnet` is split again.
5. **Agree the seams with the owner:** for each task, the public interface its tests will go through (a component's props and what the user sees, a Go module's interface, an endpoint). Write them into the task line.
6. **Write the tasks** in `TASKS.md`, citing screen codes and the ADR, ordered and linked with "blocked by":
   `[ds]` parts and `[api]` spec → `[api]` implementation and `[api-client]` generation → `[client]`/`[guest]` page.
7. **Done when** every piece of the request has a task with one area tag, a size and agreed seams, and every page task names the `[ds]` and `[api]` tasks it waits on (or says it waits on none).

### Task sizes

| Size | Fits when |
|---|---|
| `haiku` | One project, a few files, behaviour fully specified, no design choices: a token, a prop, a story, a text key, an error mapping, a config entry. |
| `sonnet` | One project, a component, page or module with choices inside an already agreed interface. |
| `opus` | Rare: a task that cannot be cut smaller without losing its point (concurrency, security-critical rules, a tricky algorithm). Say why in the task line. |

Anything bigger, or anything whose interface is still undecided, is not a task yet: settle the interface first, then split. Planning and splitting always run on the main (Opus) session.

Every task line also names its **verifier**: `sonnet`, or `opus` when the task is `opus`.

## Building every task: TDD with a separate test agent

Every task and every bug is built test-first with the `/tdd` skill (`mattpocock-skills:tdd`): red, then green, one vertical slice at a time, tests only at the agreed seams. A bug starts with a test that reproduces it.

The main session is the **orchestrator**: it splits the work, dispatches agents (up to 3 at once, on tasks in different projects or with no shared files; at most one task per project between red and green, because a committed red test fails that project's suite and blocks verifying anything else there), and moves tasks to Done. Three agents do the work:

1. **`test-writer`** (`.claude/agents/test-writer.md`, sonnet) writes the failing test for the next behaviour (one behaviour per slice; table cases of that one behaviour are fine) at an agreed seam, and shows it red for the right reason. It changes test files only. The orchestrator then stages the tests (`git add`), so any later change to them shows in `git diff`.
2. **`implementer`** (`.claude/agents/implementer.md`, dispatched with the task's size as its model) writes the least code that turns that test green, without touching test files. If it believes a test is wrong, it stops and reports; the test goes back to `test-writer`.
3. Repeat 1–2 until every behaviour in the task is covered.
4. **`verifier`** (`.claude/agents/verifier.md`, the task's verifier model) checks the task against its requirement IDs, the mockup and the checks. Verdict `pass` or `fail` with findings.
5. On `fail`, the findings go back to `implementer` (or `test-writer` for a missing test) and the task is verified again. **At most 5 attempts**; after the 5th failure the task moves to Blocked with the findings.
6. On `pass`: run the project's checks, mark the task Done, and commit (one commit per task, message `T-NNN: …`).

### Run logs and resuming

Each task in progress has a run log at `docs/runs/T-NNN.md`: the current step (`red`, `green`, `verify`), the attempt number (n of 5), the slices done and left, and the last verifier findings. The orchestrator updates it after every agent returns, before dispatching the next.

To resume after a pause: read "In progress" in `TASKS.md`, open each task's run log, check `git status` for unfinished work, and continue from the recorded step. A task with no run log restarts at `red`. Work since the last commit that the run log does not explain is checked by `verifier` before it is kept.

Tasks with no runtime behaviour (docs only) name the command or check that proves them instead.

## Where things are written down

Each kind of fact has exactly one home. Update it there, in the same change as the code.

| Kind of fact | Home |
|---|---|
| What exists today | `architecture.md` (a short map, linking to ADRs) |
| Why a decision was made | `docs/adr/` (index: `docs/adr/README.md`) |
| How to run or use a part | That part's `README.md`, plus `README-local.md` for the local stack |
| Domain terms | `GLOSSARY.md` |
| Work and its status | `TASKS.md` |
| Frontend and design-system rules | `docs/design-system-architecture.md` |

### Rules

- **Never read `docs/archive/`.** It holds stale history only. Everything still true lives in the active docs.
- **`docs/design-system-architecture.md` is frozen.** Do not edit it unless the owner explicitly asks for a change to it. If work conflicts with it, stop and ask.
- **TASKS.md:**
  - Every piece of work has a task with a permanent ID (`T-NNN`, never reused) and an area tag: `[ds]`, `[client]`, `[guest]`, `[api]`, `[api-client]`, `[infra]`, `[docs]`.
  - Keep one line per task in its status section.
  - Move a task to Done only after its tests, type check and build have been run and passed.
  - Keep the last 20 Done tasks; move older ones to `docs/archive/tasks/done-YYYY-MM.md`.
- **ADRs:**
  - Small corrections (typos, links, renamed files) are edited in place.
  - A changed decision gets a new ADR that restates everything still true, so it stands on its own. The old ADR moves to `docs/archive/adr/` and leaves the index.
  - Keep ADRs current. When code changes something an ADR describes, update or supersede it in the same change.
- **Stale information** in any active doc moves to `docs/archive/`; it is not left in place.

## Frontend rules (client and guest)

The full rules are in `docs/design-system-architecture.md`. In short:

- **Every visual primitive comes from `@eventsnap/design-system`:** inputs, search, dropdowns, buttons, text, colours, type. Apps never style them.
- **Apps may write layout CSS only**, in CSS Modules next to the page or organism. Allowed properties: display, flex, grid, gap, alignment, margin, padding, sizes, position, overflow, aspect-ratio, container queries.
- **Use tokens wherever one exists.** Spacing must be `var(--es-space-*)`. Never assign `--es-*` variables in an app.
- **No inline `style`.** Never put `className` or `style` on a design-system component; wrap it in your own element to position it.
- **When the design system lacks something or has a bug, never override or copy it in an app.**
  1. Add a `[ds]` task to `TASKS.md`.
  2. Fix it in `apps/design-system` as its own step (component, story, test, `make ds`).
  3. Then continue the app work.
- **Routing:** React Router. **Server data:** TanStack Query hooks in `src/api/`. Components never call `fetch`.
- **No hard-coded user-facing text:** use `react-i18next` (English and Nepali).
- **App folders:** `src/pages/` (one per route), `src/organisms/` and `src/molecules/` (composition only), `src/api/`. Never `src/atoms/`.

## Commands

```
make up / make down       local stack (see README-local.md)
make ds                   rebuild the design system (apps use its dist/)
make storybook            browse the design system on :6006
pnpm typecheck            all TypeScript projects
pnpm test                 tests of every workspace package (design system, api-client, client, guest)
pnpm lint                 ESLint and Stylelint rules for client and guest
make smoke                end-to-end upload check against the local stack
cd services/api && go vet ./... && go test ./...
```

Before marking a task Done, run the commands that cover what changed. If the design system changed, run `make ds` before type-checking the apps.
