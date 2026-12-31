# T-153 plan: The Kaneo board uses Kaneo's own four columns and Backlog, and what waits on the owner is assigned to them

**First, where the code differs from what the item assumes.** The item takes `PATCH /task/{id}` as a route that changes a card. On the released Kaneo 2.53.0, the version the guide's readers would pin, it takes `startDate` alone and answers 400 to anything else. `100a37d`, which T-151 to T-153 call 2.53.0, is a later, unreleased commit of Kaneo's `main` whose `package.json` still says 2.53.0. Today's bridge, run against the real 2.53.0, makes every card and then never moves one. AC-6 cannot hold there until the bridge writes through other routes, so stage 1 changes them.

## Owner questions

None.

## Answers taken

- The map, the four columns and Backlog, and the engine's states staying: D-288 §1 and §2, the owner's.
- The assignee's rule, `done, to try`, the labels, To Do as the request, Backlog as the parking, old columns left in place: D-288 §3 to §8.
- The bridge deletes nothing and writes only what differs (D-278 §3); it imports nothing of the engine and stores nothing (D-272 §9); a fake Kaneo in the tests (D-278 §7).
- Whose words and actions count, and `relay_from`: D-284, unchanged but for which card is a request.
- *To settle on a real Kaneo, whether the bridge's role may make and detach labels*: settled, yes. The bridge already needs the role Admin, for the columns, and Admin has it.
- The spec judge's four remarks beside its verdict are answered in the contract: a refused assignee, a person's cards on an old board, a done item held by a discussion, whose card gets a label. Each is the agent's choice, in drafts A and B.

## Facts

This repository:

- `columns` pairs each column with the name Kaneo gave it, `byState` maps the states, and `columnOf` lets a wait on a person override the state (`internal/bridge/card.go:28`, `:40`, `:54`). `gone` sends what is no longer listed to Done (`:235`).
- `makeColumns` finds a column by slug, then by name, makes what is missing and renames Kaneo's own to the bridge's (`internal/bridge/kaneo.go:254`, `:277`). `order` runs only on an empty project (`:289`).
- `create` sends one POST; `update` sends one PATCH with every changed field, then one PUT per custom field (`kaneo.go:474`, `:487`, `:497`). `readTasks` already reads `plannedTasks`, but neither assignee nor labels (`:341`).
- `act` takes a card in the slug of Parked for a wish to park when its item belongs elsewhere (`internal/bridge/act.go:44`); `lastEdit` says whether a person or the bridge wrote last (`:112`). `requests` reads the slug of Requests (`:133`).
- A queue entry's kind is `person`, `try` (with `ac`) or `discussion` (with `url`) (`internal/dashboard/view.go:236-255`). The dashboard needs no change.
- The column of a done card also decides whose comments are read each pass (`internal/bridge/talk.go:180`): a done item in In Review is read every pass, which is right.
- T-151's and T-152's tests and fakes hold the old board: `theColumns` (`cmd/factory-bridge/acceptance_test.go:87`), the fake's `PATCH` (`kaneo_acceptance_test.go:469`), the history written on it (`steer_fixture_acceptance_test.go:764`), the slugs `requests` and `parked` (`steer_acceptance_test.go:418-425`, `:662`, `:744`), `bridge_test.go:134-166` and `:300`, `internal/bridge/bridge_test.go` (`TestColumnOfEveryState`) and `act_test.go`.

Kaneo, **run**: its API from source on this machine, with a PostgreSQL, both the release tag `v2.53.0` (`784f16f`) and `100a37d`. Paths are under `apps/api/src` at the tag. The two answered alike except where said.

- `PATCH /task/{id}` with `{status}` or `{userId}`: 400 at the tag (`task/schema.ts:133`), 200 at `100a37d`.
- `PUT /task/status/{id}` `{status}`, `/title/` `{title}`, `/description/` `{description}`, `/priority/` `{priority}` and `/assignee/` `{userId}`: 200 on both (`task/index.ts:572`, `:725`, `:817`, `:602`, `:631`). `planned` is taken as a status; `{"userId": null}` clears; an unknown status is 400.
- `POST /task/{projectId}` takes `status: planned` and answers the card with its `id`.
- An assignee who is no member of the workspace, or no account at all, is 403 `Assignee is not a member of this workspace`, on `POST /task` too, which then makes no card.
- `POST /label` `{name, color, workspaceId, taskId}` makes the workspace's label if it is missing and attaches it, answering the card's own copy with its `id`. Asked again it answers the same copy, and it keeps the first colour. `DELETE /label/{id}/task` detaches that copy; again, it is 404.
- Roles: a Member may make a project and make and detach labels, but is refused a column (403, `project:update`) and an assignment (403, `task:assign`). An Admin may do all of it.
- The task list gives `userId` and `labels: [{id, name, color}]` on each card, in Backlog too. **Labels are paged apart**: 100 a request for the cards of a page, the rest under `relatedPage` up to `pagination.relatedTotalPages` (`task/controllers/get-tasks.ts:151`, `:251`; read, not run past one page).
- My tasks (`GET /task/assigned`) listed cards in Backlog and left out one in Done.
- A card's history has its moves with `oldStatus` and `newStatus`, `planned` included, and who made them. It has **no line for a label**, so nobody can tell who put one on.
- A person is notified of an assignment, and of each move of a card assigned to them, unless they did it themselves (`notification/index.ts:304`, `:343`).
- `POST /column/{projectId}` takes `isFinal` (`column/schema.ts`); a new project's `Done` is final and the other three are not. A rename keeps the slug.

Invariants kept: the engine does not know the bridge; the bridge has no store, no clone and no forge credential; with no account listed it asks a dashboard only for `/api/state`. Extension point: "Something that reads the factory from outside" (physical view). No package, state, step or engine field is added.

## Stages

One branch; each stage is green and could merge on its own. The contract is for both stages and for the acceptance tests, which are written before the code.

### The contract (agent's choice where D-288 is silent)

**Configuration**: one new key, `kaneo.assignee: <user id>`. Absent or empty: nobody is assigned. Only blanks: refused, exit 2. It needs no `accounts` and may be any member of the workspace.

**Columns**, by name (slug): To Do (`to-do`), In Progress (`in-progress`), In Review (`in-review`), Done (`done`). Backlog is the status `planned` and no column. The bridge finds each by slug, then by name. It makes one a person deleted, with Kaneo's name, and Done as final. A column named exactly `Ready`, `In progress` or `In review` gets Kaneo's name back; any other name stays. It makes, moves and deletes no other column.

**Where a card stands** is D-288 §2's table, by the state alone, whatever waits. The one exception is a `done` row on which something waits: In Review. A decision in `needs-person` is in In Progress, as the table has it. A state the bridge does not know goes to In Progress and is named on stderr, as today.

**Something waits on a person** when the rule that chose Needs you holds: the id is in `queue`; or `next` is `owner` or `person`; or `owner_reads` or `merge_held`; or `next` is `merge` and `merge` is not `self`.

**State and Next step**:

| Row | State | Next step |
|---|---|---|
| `done` with tries | `done, to try` | `try AC-2, try AC-3`, in the queue's order |
| any row with a discussion in the queue | the engine's | `answer` in place of the engine's; after the tries, or after `person` or `owner`, when those wait too: `try AC-2, answer` |
| any other | the engine's | the engine's, or `none` |

The description still has each criterion's text and the issue's link.

**The assignee**, on the bridge's own cards only:

| The card is assigned to | Something waits | Nothing waits |
|---|---|---|
| nobody | assign the named account | leave |
| the named account | leave | clear |
| anyone else | leave | leave |

An assignment to the named account is taken for the bridge's, whoever made it: My tasks then shows what waits and nothing else. With no account named the bridge neither assigns nor clears. The card is made first and assigned after, so a refused account never costs a card or a move. On the first refusal the bridge prints `<name>: nobody is assigned: Kaneo refused kaneo.assignee <id>: <why>`, asks no more for that repository in that pass, and writes everything else. That pass is not up to date (`--once` exits 1).

**Labels**: `blocked` for `blocked`, `parked` for `parked`, `request` for `filing` and `unready`; none elsewhere. On the bridge's own cards those three names, exactly so written, are the bridge's: it attaches the one that is right and detaches the other two wherever the card stands. It touches no other label, and no label on a person's own card. A new workspace label is made with the colour `#6b7280`; one already there keeps its own. A 404 on detaching means it is gone already. Any other refusal prints `<name>: <ID>'s label was not written: <why>`; the rest of the card is written, and the pass is not up to date.

**Steering**, where accounts are listed (the rules of T-152 otherwise unchanged: `quiet`, `relay_from`, once each, told on the card):

- A card with no factory id in To Do is a request. One in Backlog, or in any other column, is none. One moved from Backlog to To Do becomes one.
- An item's card a listed person moved to Backlog, while its state belongs elsewhere, asks for `/items/<ID>/park` once and goes back until `/api/state` says `parked`. A card the bridge itself put in Backlog asks nothing once its item leaves there.

**The order of one card's writes**: clear the assignee; detach labels; status, title, description, priority; the custom fields; assign; attach the label. Cut short anywhere, the next pass finishes it. Clearing first and assigning last spares the person a notice of each move.

**The Kaneo requests** are those of the plans of T-151 and T-152, less `PATCH /task/{id}` and `PUT /column/reorder/{projectId}`, and with:

| Request (under `/api`) | For |
|---|---|
| `PUT /task/status/{id}` `{status}`, `PUT /task/title/{id}` `{title}`, `PUT /task/description/{id}` `{description}`, `PUT /task/priority/{id}` `{priority}` | each field that differs, one request each |
| `PUT /task/assignee/{id}` `{userId}`, a user id or `null` | the assignee |
| `POST /label` `{name, color, workspaceId, taskId}` | attach a label |
| `DELETE /label/{id}/task`, with no body | detach it; `id` is the copy's in the card's `labels` |
| `GET /task/tasks/{projectId}?…&relatedPage=<n>` | labels past the first 100 of a page |
| `POST /column/{projectId}` `{name, isFinal: true}` | Done, made again; the others send `{name}` |

**For the acceptance session.** The two fakes, `kaneo_acceptance_test.go` and `steer_fixture_acceptance_test.go`, are shared fixtures. They need these requests, the assignee, the labels with their paging, and the history of a move or a priority written on the PUT routes. The fake should answer `PATCH /task/{id}` as 2.53.0 does, 400. A deleted `Done` made again must show `isFinal`. Extend them there, list them in the record, and leave T-151's and T-152's own assertions of the old columns to the build. T-153's tests keep column names of their own.

### Stage 1: the map, the columns and the two places that steer (AC-1, AC-3, AC-5, AC-6)

- `internal/bridge/card.go`: the four columns and Backlog, `columnOf` giving the place, and apart from it whether something waits; State and Next step as above; `gone` unchanged but for the names.
- `internal/bridge/kaneo.go`: one PUT per field in `update`; names given back in `makeColumns`; `order` goes, since Kaneo's four are already in order; `planned` as Backlog's slug.
- `internal/bridge/act.go`: the two slugs.
- The old assertions in the tests named under Facts move to the new places, and nothing else in them changes (draft A names the files).
- `docs/bridge.md`: "Reading the board", the table of "Steering from the board", the Kaneo version; a new section, "A board made before T-153".
- Left alone: `talk.go`, the dashboard, the engine, the configuration.

How the tests reach it: the built bridge with `--once` against the fake Kaneo and real dashboards on fixture repositories, or a dashboard's answer served again.

- AC-1: the fixtures `alpha` and `beta`, and an answer with every state: the columns by name and slug, and each card's place. No write makes, renames or reorders a column in a new project.
- AC-3: `alpha`'s T-5, with two tries open: In Review, `done, to try`, both named. One record on the base: one named. The other: Done, `done`. Beside it a done item held by a discussion alone: In Review, `done`, `answer`.
- AC-5: a listed person's own card in To Do gives one request over repeated passes; one in Backlog, older than `quiet`, none, until moved to To Do. A `ready` item's card moved to Backlog opens one pull request, goes back, and stays in Backlog once the parking is on the base. A blocked item's card asks nothing, also after the item is unblocked. An unlisted person's move is told and put back.
- AC-6: a project filled in the fake as the old bridge left it: eight columns, Kaneo's four slugs under the old names, cards in every old column, some a person's own. One pass: each card in its new place, the same number of cards, eight columns, three names given back, and a fourth a person had renamed left. The second pass writes nothing.

### Stage 2: the assignee and the labels (AC-2, AC-4; AC-7 is tried on it after the merge)

- `internal/bridge/config.go`: `assignee`. `card.go`: whom and which label a card wants. `kaneo.go`: `userId` and `labels` in `task`, the related pages in `readTasks`, the id of a card just made, the writes in their order. `pass.go`: the two refusals.
- `docs/bridge.md`: the key, the role, how to find a user id, the labels, My tasks. Scenarios T-151 and T-152, and the development view's `internal/bridge` row where it says what is mapped.

How the tests reach it: as stage 1.

- AC-2: every kind of wait assigns, wherever the card stands, and none of those cards is in a final column; the wait ends and the next pass clears. A card assigned to another account keeps it, waiting or not. With no `assignee`, no assignee is written, and one already there stays. A refused account: every card is still made and moved, one line on stderr, exit 1.
- AC-4: `blocked`, `parked`, `filing` and `unready` each with its one label; blocked to ready loses it, blocked to parked swaps it; a person's `customer` label stays throughout, as does `blocked` on a person's own card. One project with more than 100 labels on a page of cards: the second pass writes nothing. A refused label costs no move.
- AC-1's and AC-6's second pass, which writes nothing, runs again with an assignee named. A pass cut short after each of its writes in turn, assignment and label included, is finished by the next.
- AC-7: the owner's, by "A board made before T-153" in the guide.

## Decisions to record

Ids from `make next-id P=D` at the build (D-289 while planning). Both `proposed`; every point is the agent's choice.

**A. The bridge changes a card one field at a time, through routes the released Kaneo has**

*Context*: the bridge was written from commit `100a37d`, taken for 2.53.0. The release's `PATCH /task/{id}` takes `startDate` alone, so on it no card ever moved. Found by running both.

1. A changed title, description, priority, status and assignee each go through their own `PUT /task/<field>/{id}`, which both have.
2. The fake Kaneo refuses `PATCH /task/{id}`, as the release does. What it answers follows the release tag `v2.53.0`, `784f16f`, not `main`.
3. T-151's and T-152's tests assert the board D-288 replaces, so this item changes them: `cmd/factory-bridge/acceptance_test.go`, `kaneo_acceptance_test.go`, `steer_acceptance_test.go`, `steer_fixture_acceptance_test.go` and `bridge_test.go`. Only column names, slugs, the State and Next step of a done item that waits, and the fakes' routes change.

Not taken: `PUT /task/{id}`, which replaces the whole card, position and dates included, and would undo a person's edit made meanwhile; `PATCH` first and the others when it is refused (two paths, one of them tested by nobody); telling the operator to run `main`.

Consequences: a card whose title and column both change costs two requests, not one, of the 80 a minute.

Supersedes nothing; it corrects the version named in D-278's Context.

**B. What the bridge takes for its own on a card: the named account's assignment and three label names**

1. An assignment to `kaneo.assignee` on a card where nothing waits is cleared, whoever made it. Telling whose it was needs the card's history on every pass, and My tasks is to show what waits and nothing else.
2. `blocked`, `parked` and `request` are the bridge's names on its own cards. Kaneo's history has no line for a label, so whose it is cannot be known. A person who wants such a mark uses another name.
3. An account Kaneo refuses costs the assignments and nothing else, and a refused label only itself. Both are said, and the pass counts as not up to date.
4. A discussion that waits for a person's answer reads `answer` as its Next step, whatever the state: `factory run` starts nothing on that item until then (T-149).
5. A board made before keeps a person's own cards where they stand. One in To Do, made since `relay_from`, is a request on the first pass; one in the old Requests column is no longer read. The guide says to look at both before updating.

Not taken: a `State` other than the engine's for a done item with a discussion (D-288 §1 allows one addition, and this is not it); leaving old cards in To Do out by a second date (a key for one pass).

Consequences: a named account that is changed later leaves the old one's assignments on the board, for they then read as another person's. The guide says to clear them.

Supersedes nothing; D-288 §3 to §7 stand.

## Verification

- Each stage: `make lint`, `go test -count=1 ./internal/bridge ./cmd/factory-bridge ./tools/process`, then `make lint test-fast`. `make check` before the branch is pushed. No command of `factory` changes, so none of the six command-test packages is reached.
- `git diff --name-only origin/main` lists no `checks:` path, and `go list -deps ./cmd/factory-bridge` names no package of this module but `internal/bridge`.
- **Against a real Kaneo 2.53.0**, by the recipe below, when the build's machine has the network: a project filled by the bridge built from `origin/main`, then a pass of the new one with an assignee, then a second that writes nothing. If it cannot be done, `ship-notes.md` says so: a green fake is what hid the `PATCH`.
- By hand: read `docs/bridge.md` from top to bottom as an operator with an old board.

## For the build session

- **Gotcha to write, "Testing an adapter or a fake forge"**: a real Kaneo runs here without Docker. In a directory under `/tmp`: `npm i node@24 pnpm@12.18.0 @embedded-postgres/linux-x64@16.16.0-beta.19`; `initdb -A trust` and start that PostgreSQL on a free port; clone `usekaneo/kaneo` at the tag; `pnpm install --frozen-lockfile --ignore-scripts --filter '@kaneo/api...'`; `CI=1 pnpm --filter '@kaneo/api^...' run build`; then in `apps/api`, `node --import tsx src/index.ts` with `DATABASE_URL`, `AUTH_SECRET`, `KANEO_API_URL` and `KANEO_CLIENT_URL`. Its port is written in `src/index.ts` (`port = 1337`). Requests to `/api/auth/*` need an `Origin` equal to `KANEO_CLIENT_URL`. Accounts, workspaces, invitations and keys are made by `/auth/sign-up/email`, `/auth/organization/create`, `/auth/organization/invite-member` with `accept-invitation`, and `/auth/api-key/create`.
- **Gotcha, same place**: `package.json`'s version on Kaneo's `main` is the last release's, so a commit that says 2.53.0 need not be 2.53.0. Read a tag.
- `docs/bridge.md`, stale or missing:
  - line 45 names `100a37d` as 2.53.0 and says the bridge never met a real one. Name the release, and that T-153's requests were tried on it.
  - "Create an account" names no role. It must be Admin: a Member is refused the columns and the assignments.
  - How to find a user id says to list any account and comment. For `assignee` alone, `GET <url>/api/workspace/<workspace id>/members` with the key should list them; the route was read, not asked, so try it first.
  - My tasks lists 100 cards at most, and hides an assigned card if somebody makes its column final.
  - "A board made before T-153": before updating, look at your own cards in Ready, now To Do, and move those that are no request to Backlog; move what waits in Requests to To Do; then update, let one pass end, and delete Requests, Blocked, Needs you and Parked, which Kaneo refuses while a card is in them.
  - A week of T-151 AC-5 starts after this item.
- Scenario T-151 says "the eight columns" and "or Needs you when it waits on a person"; T-152 says "in Requests" and "to Parked", in its trigger and steps 2 and 3. No architecture view names a column of the board.
- `slugs` has no entry for Backlog unless one is put there: `act` and `update` both look a place up in it, and a missing one reads as an empty status.
- `act_test.go`'s desk builds its `slugs` by hand.
- `deadcode` fails lint on what only stage 2 calls: add each function in the stage that uses it. `order` and `column.was` leave dead code behind if half removed.
- `TestAcceptanceT151OneCardPerItem` cuts a pass after each write in turn, so every new write is tried there with no new test; keep its loop.
- A criterion's `T-153 AC-n` must be literal on the `t.Run(` or `func Test` line, not in a `const` (D-287).

## Read first

- `docs/decisions/D-288.md`
- `docs/decisions/D-278.md`
- `docs/decisions/D-284.md`
- `docs/bridge.md`
- `docs/architecture/scenarios/T-151.md`
- `docs/architecture/scenarios/T-152.md`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#testing-an-adapter-or-a-fake-forge`
- `docs/gotchas.md#fixture-repositories-and-test-churn`
