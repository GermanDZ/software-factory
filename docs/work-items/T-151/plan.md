# T-151 plan: The owner sees the items of every repository on the factory on one Kaneo board, kept current by a bridge that only reads the factory

## Owner questions

None.

## Answers taken

- The bridge is a separate program here, reads `factory dashboard`'s API, imports none of the engine or the runner, polls, and keeps no database (D-272 §9). The board never sets state (D-272 §10).
- Nothing is relayed or acted on (T-152). A card a person made has no factory id, and this item leaves it alone.
- The dashboards stay on `127.0.0.1` with their `Host` check (D-065 §1), so the bridge shares their network namespace.
- The item's draft decisions are kept: Kaneo, the bridge and the dashboards on another machine, a one-way copy of the run log, a fake Kaneo in tests, the key from a file or the environment.
- The spec judge's three findings (its fail is observed, so it routes as a pass) are answered here, since a plan does not rewrite criteria:
  - *How long it has waited*: the card carries the date the wait began, as `/api/state` gives it, and stays empty where the engine gives none (draft B §3). An age in days would also rewrite every waiting card daily, against AC-2.
  - *Which items get a card*: every one, done ones included. The limit does not force a cut (Facts), so AC-1 holds as written.
  - *A done item with a try waiting*: one card, in Needs you, naming each criterion to try.
- The same judge's note on AC-5's week against the 7-day measure (D-162): left to the owner, who runs the try.

## Facts

This repository, checked in the code:

- `View` (`internal/dashboard/view.go:22-39`) has `items`, `queue`, `running` and `timeline`. `readView` puts every row but tries in `items` with `cost_usd` (`:203-209`), and tries and `needs-person` rows in `queue` (`:215-231`). A done item with a try is therefore in both, under one id.
- With no run log, `readLog` returns no entries and no error (`internal/runner/runner.go:1302`), so every `cost_usd` is 0 and nothing in the answer says why. **A field is missing** (AC-6).
- A pull request waiting on a person cannot always be told from one the factory merges. `shipped` reads next `sf-ship` under `merge: self` and `merge` otherwise (`internal/state/state.go:2206-2210`), but `filing` and `judged` read `merge` under both (`nextStep`). **A second field is missing**: who merges (`Engine.MergesSelf`, `state.go:2217`).
- A `needs-owner` item reads next `sf-judge-owner` where the owner judge runs (`state.go:2203`): a session's work, not a person's.
- `waiting_since` is set only on `needs-person` and try rows (`state.go:152-157`).
- `decisionRows` lists only `proposed`, `judged` and `needs-person` decisions (`internal/state/decisions.go:217`). So `/api/state` already gives exactly the decisions waiting on someone, and a decided one leaves the answer.
- The guard refuses any `Host` but `127.0.0.1:<port>`, `localhost` included (`internal/dashboard/steer.go:49`).
- `factory dashboard` prints its URL on **stderr** (`cmd/factory/internal/cli/cli.go`, `d.Serve(ctx, *port, p.stderr)`).
- Each request fetches origin and asks the forge once for every pull request. Locally, `factory --offline --json status --all` gave 218 rows (209 ids, 204 done, 9 tries) in 1.0 s.
- `go list ./...` gives `make test-fast` its packages (`Makefile:46`), so new ones need no Makefile edit. `Makefile`, `go.mod` and `tools/process/` are `checks:` paths: **the build changes none of them**, or the pull request becomes the owner's to merge (D-254).

Kaneo, from its source at commit `100a37d`, version 2.53.0 (MIT), paths under `apps/api/src`. **Read, not run**: its site was out of reach from this container. AC-5 is the first contact with a real one.

- Routes are under `/api` (`index.ts:385`). A key goes in `x-api-key` or as a bearer token (`utils/authenticate-api-request.ts`). The limit is 100 requests per 60 s per key, reads included (`auth.ts:699-703`); a 429 carries `Retry-After` (`utils/rate-limit-headers.ts`).
- Creating a task takes `customFields` and writes the task and its values in one transaction (`task/controllers/create-task.ts`), so a card never exists without its id. One request per card: 209 cards take about three minutes at 80 a minute.
- A caller's own id (`creationId`) works only for subtasks (`task/schema.ts:149-163`), and the bulk import takes no custom fields (`:203-223`). Neither is used.
- A new project starts with four columns, slugs `to-do`, `in-progress`, `in-review`, `done`, the last one final (`project/controllers/insert-project.ts`). A column's slug never changes on a rename, and a second column of the same name gets `-2` (`column/available-slug.ts`). A task's `status` is its column's slug.
- A project key is unique in its workspace, ignoring case, archived projects included (`project/project-key.ts`). Field names are not unique.
- The task list is paged at 100 at most, with `pagination.total` and `totalPages`, and holds archived and planned tasks in their own lists (`task/response.ts:186-216`). `sortBy=number` is a stable order.
- Duplicating a card in Kaneo copies its field values (`task/index.ts`, `duplicateTaskRoute`), so a person can make two cards with one id.
- Number and date fields refuse free text (`task/validate-task-fields.ts`), so a cost that may be "not known" is a text field.

Invariants kept: dependencies point one way (development view); the factory still hosts nothing and the one server is `factory dashboard` (physical view); read-only commands have no side effect. Extension point: "A package" in the development view; the physical view has no row for a companion program, so stage 2 adds one.

## Stages

One branch; each stage is green and could merge on its own. The contract below is for both stages and for the acceptance tests, which are written before the code.

### The contract (agent's choice)

**The program.** `cmd/factory-bridge` (`main` only) over `internal/bridge`, which imports no package of this module. `factory-bridge --config <file> [--once]`. `--once` does one pass and exits 0, or 1 when a repository was not brought up to date. A bad flag or configuration exits 2 before any request. Without `--once` it loops until SIGINT or SIGTERM. Messages go to stderr, each naming the repository or Kaneo; the key is never in one.

**The configuration.** An unknown key is refused, and so are two repositories with one name, key or dashboard, and a dashboard that is not `http://127.0.0.1:<port>`.

```yaml
kaneo:
  url: http://127.0.0.1:5173      # the routes are under <url>/api
  workspace: <workspace id>
  key_file: /etc/factory-bridge/kaneo.key   # or FACTORY_BRIDGE_KANEO_KEY, which wins
  requests_per_minute: 80         # default
interval: 5m                      # default, from one pass's start to the next's
timeout: 2m                       # default, for one dashboard's answer
repositories:
  - {name: software-factory, key: SF, dashboard: "http://127.0.0.1:7733"}
```

**`/api/state` gains two fields.** `run_log` (boolean): the clone's run log was read and holds a line. `merge`: `self` when the factory merges, else `owner`. A dashboard without them reads as no run log and `owner`.

**Columns**, in this order, by name (slug): Requests (`requests`), Ready (`to-do`, Kaneo's own "To Do" renamed), Blocked (`blocked`), In progress (`in-progress`), In review (`in-review`), Needs you (`needs-you`), Parked (`parked`), Done (`done`). The first rule that holds decides:

1. Needs you: the id is in `queue`; or `next` is `owner` or `person`; or `owner_reads` or `merge_held` is true; or `next` is `merge` and `merge` is not `self`.
2. By state: Requests `filing`, `unready`; Ready `ready`; Blocked `blocked`; In review `built`, `verified`, `shipped`, `commented`, `conflicted`, `proposed`, `judged`; Parked `parked`; Done `done`, `decided`; In progress every other. A state the bridge does not know goes there too, and is named on stderr.

**A card.** Title `<ID> <title>`. Priority: `critical` is Kaneo's `urgent`, `high`, `medium` and `low` are themselves, none is `no-priority`. Custom fields, all optional, by name:

| Field | Type | Value |
|---|---|---|
| `Factory id` | text | the id |
| `State` | text | the exact state |
| `Next step` | text | `next`, or `none` |
| `Cost` | text | `$12.34`, or `not known` when `run_log` is not true |
| `Waiting since` | date | `YYYY-MM-DD` in UTC, from `waiting_since`; the oldest of several; empty when there is none |

The description holds the branch and pull request when there are any, each queue entry's reasons, or `To try: AC-n <criterion>` for a try, and a last line `Factory card: <ID>`. It is cut at 16 KiB, keeping that line. It leaves out the engine's notes, which change with every commit.

**The Kaneo requests used**, and no others:

| Request (under `/api`) | For |
|---|---|
| `GET /project?workspaceId=&includeArchived=true` | find a project by its key |
| `POST /project` `{name, workspaceId, icon, slug}` | make it |
| `GET /column/{projectId}`, `POST /column/{projectId}` `{name}`, `PUT /column/{id}` `{name}`, `PUT /column/reorder/{projectId}` `{columns: [{id, position}]}` | the columns |
| `GET /custom-field/project/{projectId}`, `POST /custom-field` `{projectId, name, type}` | the fields |
| `GET /custom-field/project/{projectId}/values` | every card's values |
| `GET /task/tasks/{projectId}?limit=100&page=&sortBy=number&sortOrder=asc` | every card |
| `POST /task/{projectId}` `{title, description, priority, status, customFields: [{fieldId, value}]}` | a new card |
| `PATCH /task/{id}`, only the fields of `title`, `description`, `priority`, `status` that differ | a changed card |
| `PUT /custom-field/value` `{taskId, fieldId, value}` | a changed field |

The bridge asks a dashboard for `GET /api/state` and nothing else.

### Stage 1: one pass (AC-1, AC-2, AC-3, AC-6)

Adds `cmd/factory-bridge/main.go` and `internal/bridge/` (`config.go`, `factory.go` for `/api/state`, `card.go` for the mapping, `kaneo.go` for the client and its pacing, `pass.go`). Changes `internal/dashboard/view.go` for the two fields. Adds the rows of the development view's layout, package map, dependencies and test layers.

A pass takes the repositories in turn:

1. Read `/api/state`.
2. Make what the project lacks: the project, its columns, its fields. Each is looked for before it is made, so a setup cut short goes on. Columns are put in order only while the project holds no card; after that a person's order stands.
3. Read every card and every value. If the pages hold a different number of cards than `pagination.total`, or that total changes between pages, stop this repository: a card missed there would be made twice.
4. Match by `Factory id`; failing that, by the description's last line. Of two cards with one id, keep the lowest `number`, leave the other and say so.
5. Write only what differs. An archived card, or one in another column, goes back to its state's.
6. A card whose id is no longer in the answer goes to Done: a decision's (`D-`) with state `decided`, another with `not listed`; next `none`, no wait, its cost as it was. **The bridge deletes nothing.**

A create whose answer never came is not sent again in that pass: the next pass reads the board first and finds the card if it was made. A lock on the configuration file (`flock`) refuses a second bridge on the same machine, `--once` beside the loop included. The client follows no redirect, since Go would carry `x-api-key` along.

How the tests reach it: they build and run the binary with `--once` against a fake Kaneo (`httptest`) that keeps projects, columns, fields and cards and records every request.

- AC-1: two real `factory dashboard` processes on fixture repositories; between them a ready, a building, a parked and a done item, a done one with a try, a proposed decision and a `needs-person` one.
- AC-2: a second run records no write; after a push that moves one item, only that card's id is written; a run whose create is stored but whose connection is dropped, then another run, leaves one card per id.
- AC-3: move a card in the fake, run, compare; `git for-each-ref` and `git rev-list --all --count` on the origin are the same before and after, and a fake `gh` saw no write.
- AC-6: the same repository without, then with, a `runs.jsonl`; an item with no session then says `$0.00`.
- Table tests in `internal/bridge` cover the column rules for every name in `state.Names()` and the pacing with an injected clock.

Left alone: the engine, `page.html`, `factory board`, the `Makefile`.

### Stage 2: the loop, failures, and running it (AC-4, AC-5)

Adds the loop to `internal/bridge`, `docs/bridge.md`, `docs/architecture/scenarios/T-151.md`, and the lines in the physical view (pieces, trust boundaries, extension points), the process view, `docs/vision.md` and `README.md`.

- A dashboard that refuses, times out, or answers anything but 200 with JSON: `factory-bridge: <name>: dashboard <url> did not answer: <why>; its cards are left as they are`, and the next repository goes on. Its `notes` (a failed fetch, for one) are printed, and the pass goes on with what it gave.
- Kaneo refusing, timing out (30 s), or answering 401 or 5xx: `factory-bridge: kaneo <url> did not answer: <why>`, and the pass ends. A 429 waits for `Retry-After` and sends again; one longer than a minute, or with none, ends the pass.
- Any other 4xx on one card is reported with its id, and the pass goes on with the next card.
- The loop starts a pass each `interval` and never two at once. It outlives every failure above.

AC-4's test runs the binary with a one-second interval. It closes one dashboard, then the fake Kaneo, checks what stderr names, that the first repository's cards are untouched while the other's change, and that both catch up once back. AC-5 is `[tried]`: `docs/bridge.md` is what the owner follows for it.

`docs/bridge.md` covers:

- the machine, its clones, and a forge token that can only read;
- one `factory dashboard --port` per repository, started by a service manager and not by the bridge, and the bridge beside them, as systemd units; for containers, one shared network namespace;
- building the bridge: `go build -o bin/factory-bridge ./cmd/factory-bridge`, or `go install`;
- Kaneo from its own `compose.yml`, with the image pinned to a version, since that file says `latest` and publishes its port on every address; projects kept private; its GitHub integration off (D-272, Rejected);
- the one-way copy of `runs.jsonl` into `<git common dir>/factory/`, to a temporary name and then renamed, and that no `factory run` or `factory step` uses that clone;
- what the board does not show: live sessions, and anything newer than the last pass. A repository that stopped answering is seen in the bridge's log, not on the board.

## Decisions to record

Ids from `make next-id P=D` at the build (D-278 while planning; T-149's branch holds D-275 to D-277). Both `proposed`, both the agent's choice.

**A. The bridge, the dashboards and Kaneo run together on a machine that is not the factory's; the bridge starts nothing and only reads**

1. They run on one always-on machine with a clone of each repository. The factory's container is not opened up for them.
2. The dashboards keep `127.0.0.1` and their `Host` check, so the bridge shares their network namespace. It expects them running: a service manager restarts them better than the bridge would, and it then needs neither the clones nor the forge.
3. The clones' forge token reads and does not write, so the dashboards' write routes fail there. T-152 decides what more it needs.
4. The operator copies the run log one way into each clone. The bridge does not fetch it.
5. Kaneo's key comes from `key_file` or `FACTORY_BRIDGE_KANEO_KEY`. A key written in the configuration is refused as an unknown field.
6. A pass every five minutes, at most 80 of Kaneo's 100 requests a minute.

Rejected: the bridge starting the dashboards; a dashboard that listens on other addresses (D-065 §1).

**B. The board holds one card per item, found by the factory's id; the bridge writes only what differs and deletes nothing**

1. Every item has a card, done ones included, and so has each decision `/api/state` lists. A decision that leaves the list goes to Done.
2. The card is found by its `Factory id` field, then by its description's last line. Nothing else remembers it.
3. A wait is shown as the date it began, only where the engine dates it: a `needs-person` row and a try. A proposed decision or an item whose pull request the owner merges shows none. Dating those is an engine change, left until the board is used.
4. Needs you holds what waits on a person, not on the owner judge. Blocked is a column of its own, added to the seven the item proposed, so that Ready means it can start.
5. `/api/state` gains `run_log` and `merge`, the two things a reader could not tell from it.
6. Tests run against a fake Kaneo written from its source at 2.53.0. A change in Kaneo's API is found by running it, not by `make check`.

Rejected: leaving out old done items (the limit does not need it, and a card would vanish); an age in days (a write per card per day); Kaneo's bulk import (it takes no custom fields).

## Verification

- Each stage: `make lint`, `go test -count=1 ./internal/bridge ./cmd/factory-bridge ./internal/dashboard`, then `make lint test-fast`. `make check` before the branch is pushed.
- Stage 1 changes `/api/state`, so also `make test-fast FAST_PKGS="./cmd/factory/statustest ./cmd/factory/mergetest"`.
- `go list -deps ./cmd/factory-bridge` names no package of this module but `internal/bridge`.
- `git diff --name-only origin/main` lists no `checks:` path.
- By hand: `bin/factory dashboard --port 7733` here, and the bridge with `--once` against a small stand-in for Kaneo. Every id of `status --all --json` has one card, and a second run writes nothing.
- Not verified before the merge: a real Kaneo. `ship-notes.md` says so.

## For the build session

- Gotcha, "Decisions, steering and the dashboard": `/api/state`'s `cost_usd` is 0 both for no session and for no run log; `run_log` tells them apart.
- Gotcha, same section: `next: merge` on a `filing` or `judged` row does not say who merges; `merge` in `/api/state` does.
- `factory dashboard --port 0` prints its URL on stderr. A test that starts it reads that line, ends the process and waits for it.
- Get the factory binary from `testbin.Factory`, never a `go build` of `cmd/factory` (T-144). `internal/testbin` has no helper for another command, so the bridge's tests build it once per process in `TestMain`. That `TestMain` calls `testgit.Main` (T-068), and a fake `gh` is written with `testbin.WriteFile`.
- `sf-acceptance` runs first (`acceptance_author`), when `./cmd/factory-bridge` has no `main`: a build failure there must fail the test, not the test's compilation. The development view must name the package, or `TestDevelopmentViewNamesEveryPackage` fails: that is the build's to add.
- `deadcode` fails lint on a function only a later stage calls: add the loop in stage 2, not before.
- View budgets are bytes per section (D-264): 12,000, and 600 for a package row. The process view's "Failure and recovery" and "Filing" are nearly full, so put the bridge under "The dashboard" (6.7 KB).
- Stale docs: `docs/vision.md:46` puts a hosted dashboard out of scope "until an adopting repository needs one". Say that the operator may run a tracker and the bridge, and that the factory still hosts nothing (D-272, Consequences). The process view opens with "The factory has no daemon", and the development view with "one binary": both need the bridge named.
- The item's Notes name seven columns. The build may leave them, since decision B §4 says why there are eight.

## Read first

- `docs/decisions/D-272.md`
- `docs/decisions/D-065.md`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#package-dependencies`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/physical-view.md#the-pieces`
- `docs/architecture/physical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/scenarios/T-033.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#decisions-steering-and-the-dashboard`
- `docs/gotchas.md#fixture-repositories-and-test-churn`
- `docs/gotchas.md#testing-an-adapter-or-a-fake-forge`
