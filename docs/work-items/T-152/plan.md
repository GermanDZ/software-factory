# T-152 plan: What the owner does on the Kaneo board reaches the factory, and the factory's replies reach the board

## Owner questions

None.

## Answers taken

- Discussions live on GitHub issues; the bridge polls, keeps no database, imports none of the engine, and relays only the listed accounts and the repositories named (D-272 §1, §9 to §11).
- The board never sets a state: an action is a request to the dashboard, and the card shows the new value only when `/api/state` gives it (D-272 §10, AC-4).
- The dashboard's `Host` and `Origin` guard and its 409 on a claimed item stand (D-065 §1, §3). With the inbox on, a request opens an issue (D-070).
- A step is started only where the configuration says so, off by default, and off for this repository (the item's Notes). `factory run` already answers a reply before new work (D-277 §1), so AC-6 needs nothing more from it.
- The spec judge's fail is observed, so it routes as a pass. Its six findings are settled here, since a plan does not rewrite criteria (each the agent's choice):
  - *AC-5, budgets*: no step starts while the adapter's budgets or usage limits leave no room.
  - *AC-5, a stuck reply*: it is not started again until a new comment, and the card says so.
  - *AC-3, a paid `factory file`*: with the inbox off, a request is filed only where the configuration lets the bridge start sessions. Elsewhere the card says it was not made, and why.
  - *AC-6, discussions off*: the comment is still relayed, and the card says no session answers until the adapter has `discussions: true`.
  - *AC-1, a decision with no issue*: an issue is opened for it as for an item.
  - *AC-1, whose replies*: those in the answer form (`factory: answer`, `question`, `proposal`, `applied`). What the owner writes on GitHub is not copied to the card.

## Facts

This repository, checked in the code:

- The bridge asks for `GET /api/state` alone (`internal/bridge/factory.go:71`) and leaves a card with no factory id alone (`internal/bridge/card.go:191`). T-151's tests fail on any other request to a dashboard (`cmd/factory-bridge/fixture_acceptance_test.go:345`) or to Kaneo, so **with no account listed the bridge must behave exactly as today**.
- The write routes answer an HTML page or plain text (`internal/dashboard/steer.go:75-107`). Nothing makes them safe to repeat: the branch carries a time stamp (`:192`, `:212`), and `publishPR` looks only for an *open* pull request (`internal/tools/forge.go:168`).
- `/request` with the inbox off runs `Runner.File` inside the request (`steer.go:294`), while the bridge waits 2 minutes at most by default (`internal/bridge/config.go:50`).
- An issue's `factory:covered` marker is read from trusted **comments** only, by the inbox (`coveredBy`, `internal/runner/inbox.go:155`) and by the engine (`Engine.discuss`, `internal/state/discussions.go:162`). Both already hold the issue's body and its author's association, so a marker **in the body** closes the gap the Notes name: the issue is never there without it.
- `Engine.Discussions` gives nothing when the adapter has discussions off (`discussions.go:142`) and lists open issues only (`:277`). A reply posted just before its issue closes would never be seen.
- A relayed comment reads as a person's: `ownCommentRe` matches only the covered and shipped sentences (`discussions.go:106`), and `ReplyForm` reads the first line only (`:117`).
- `Runner.Step` checks only that the item is not held (`internal/runner/runner.go:394`). The pause, the budgets, the usage limits and the stuck reply are read in `Run`'s loop (`runner.go:1095-1135`, `pace.go:59`) and `leaveStuckReplies` (`discuss.go:90`, unexported).
- `Running` counts any live pid (`internal/runner/start.go:19`), while `Held` leaves out the reader's own (`:126`). So a step run inside the dashboard's process is seen by a check on `Running`, not by one on `Held`.
- `factory dashboard` already loads the plugin a session needs (`cmd/factory/internal/cli/cli.go:474-498`), and `runSession` handles SIGTERM itself (`runner.go:2174`). `Serve` waits for no session (`internal/dashboard/dashboard.go:100`).
- `/api/state` already gives `running` and `paused` (`internal/dashboard/view.go:23-46`).

Kaneo, from its source at `100a37d` (2.53.0), paths under `apps/api/src`. **Read, not run**:

- `GET /comment/{taskId}` lists a card's comments oldest first with `id`, `userId`, `content`, `createdAt`; `POST /comment/{taskId}` `{content}` adds one, at most 10,000 characters (`comment/index.ts`, `comment/schema.ts`). Content is stored as it is sent, and the web editor reads it as markdown.
- No route lists a project's comments, and a card in the task list does not say it has any. Reading 210 cards costs 210 requests of the 80 a minute.
- `GET /activity/workspace/{workspaceId}` gives the workspace's 20 newest events with `type` and `taskId` (`activity/controllers/get-workspace-activities.ts`): a hint, not a full list. Search with `type=comments` was rejected: listing everything needs an unescaped `%`.
- `GET /activity/{taskId}?limit=100` gives a card's events newest first with `id`, `type`, `userId`. `created`, `status_changed` and `priority_changed` name who did it (`task/controllers/create-task.ts:277`, `task-mutation-effects.ts:55`). An automation's has no `userId`.
- `GET /user/me` gives the key's own account (`user/index.ts:34`). A card in the task list has `createdAt`.

Invariants kept: the engine stores nothing and does not know the bridge; the bridge has no store, no clone and no forge credential; dependencies point one way. Extension point: "Something that reads the factory from outside" (physical view), which now also writes, through the dashboard only.

## Stages

One branch; each stage is green and could merge on its own. The contract is for every stage and for the acceptance tests, which are written before the code.

### The contract (agent's choice)

**The bridge's configuration** gains four keys. A repository with `relay_from` or `start` while `kaneo.accounts` is empty, or with `start` and no `relay_from`, is refused with exit 2.

```yaml
kaneo:
  accounts: [<Kaneo user id>]     # whose comments and actions count; empty: the board only shows, as before
quiet: 1m                         # default; how long a discussion must be quiet before a step starts
repositories:
  - name: software-factory
    key: SF
    dashboard: "http://127.0.0.1:7733"
    relay_from: 2026-12-31        # relay what was written from this UTC day on; absent: relay nothing
    start: true                   # the bridge may start paid sessions here; default false
```

`relay_from` is a day and not a switch, so that turning it on does not publish old notes. It covers every word typed: comments and requests. A priority or parking carries no words and needs only a listed account.

The bridge's key belongs to an account of its own. It asks `GET /user/me` each pass. If that account is listed, it says so, only shows the board, and the pass counts as failed.

**The dashboard.** Every write route answers JSON when `Accept` is `application/json`: `{"done": "<text>", "url": "<link or empty>"}`, or `{"error": "<text>", "reason": "<word>"}` with the status it has today. Without it, pages stay as they are. Relays and keyed actions run one at a time.

| Route | Does |
|---|---|
| `GET /api/discussions` | `{"off": "<why no session answers, or empty>", "threads": [{id, issue, url, open, state, owed_at, comments: [{id, at, form, from, url, body}]}]}`: the linked issues that are open, or closed and updated in the last 14 days, whatever `discussions:` says; trusted comments only. `form` is the answer form or empty, `from` the board comment it was relayed from, `owed_at` the time of the newest unread comment |
| `POST /discussions/{id}/comments` | JSON `{"comments": [{"key", "at", "text"}]}`: relays one card's comments in order, and answers `{"issue", "url", "opened", "off", "comments": [{"key", "url"}]}` |
| `POST /discussions/{id}/reply` | form `issue`: starts the step and answers 202, or 409 with `reason` `busy`, `paused`, `stuck`, `budget`, `refused` or `not-owed` |
| `POST /items/{id}/park`, `/priority` | take an optional form `key` (`[A-Za-z0-9_-]{1,64}`), which replaces the time stamp in the branch's name; a pull request with that head, open or not, is answered again |
| `POST /request` | takes `key`, `sessions=no` and `asked=yes` (stage 2) |

**On GitHub.** A relayed comment is `From the board:`, a blank line, the text with each `<!--` written `&lt;!--`, and `<!-- factory:board <key> -->`. The first line keeps a typed `factory: answer` from reading as a reply, and the account's name is not published. Before posting, the route looks for that marker on the linked issues, open or updated since a day before the oldest comment given. It uses the id's open issue: the one that waits on a person, else the lowest number. With none it runs `gh issue create`, titled `<ID>: <title>`, with `<!-- factory:covered <ID> -->` in the body.

The `gh` calls are the listing there is (`api graphql`, `states: OPEN`), the same for `states: CLOSED` with `filterBy: {since: …}`, `issue create`, and `api -X POST repos/{owner}/{repo}/issues/<n>/comments`.

**On the card** the bridge writes comments from its own account. The last line is a marker, `<!-- factory-bridge: <word> <ids> -->`, read back only from that account's comments. It is the bridge's only memory.

| When | The comment says |
|---|---|
| relayed | `Relayed to <url>.` and one of: `It waits for the next factory run.`; `A session answers after a quiet minute.` (`start`); `No session answers: <off>.` |
| not relayed | `Not relayed: ` and why: the account (by its id) is not listed, this repository's comments are not relayed, it was made before `relay_from`, or the dashboard's refusal (a 4xx) |
| a reply | the reply's text without its marker, and its link; past 9,000 characters it is cut |
| priority or parking | `Asked: <what>. Pending in <pull request>; the card changes once it merges.` or `Not done: <why>.` |
| a stuck reply | `The session that should answer got stuck; write again to try once more.` |

A comment one of these names is settled for good. A dashboard that does not answer, or answers 5xx, settles nothing and the next pass tries again; for a priority or parking a 5xx is shown as the reason, since the route may be refused by the forge every time.

**Kaneo requests added** to T-151's list, used only when an account is listed: `GET /user/me`, `GET /activity/workspace/{id}`, `GET /comment/{taskId}`, `POST /comment/{taskId}`, `GET /activity/{taskId}?limit=100`.

**Which cards' comments a pass reads**: every card not in Done, every card with a thread, every card the workspace's feed names in a comment, and 20 of the rest in turn; `--once` reads all. A comment on an old done card is thus seen at once or, with a busy feed, some passes later, and never lost.

### Stage 1: comments both ways (AC-1, AC-2, AC-6)

- `internal/state/discussions.go`: read the covered marker from a trusted issue's body as well; list issues closed since a time; link any list of issues, not only the adapter's open ones. `internal/runner/inbox.go`: read the body's marker too.
- `internal/tools/relay.go`: the relay above. `internal/dashboard/discuss.go`: the first two routes. `steer.go`: JSON answers.
- `internal/bridge/config.go`, `kaneo.go`, `factory.go`, and `talk.go`: whose words count, relaying, copying replies, what the card says. One request carries all of a card's new comments, so two of them never open two issues.
- Left alone: `Engine.Discussions` and what `status` and `run` list, apart from the body's marker.

How the tests reach it: the built bridge with `--once` against a fake Kaneo with comments and events, and real `factory dashboard` processes on fixture repositories with a fake `gh` that keeps issues and comments.

- AC-1: an item with an open issue, an item and a decision with none. Two comments on one card, three passes, and a pass whose answer is dropped after each write in turn: each comment is once on the issue, one issue is opened, each reply is once on the card, also when its issue closed first. `factory inbox` run after the issue is opened files nothing.
- AC-2: an unlisted account, and a listed one on a repository with no `relay_from`: the fake `gh` saw no write, no `claude` ran, the card says it was not relayed. Also a comment made before the day.
- AC-6: with no `start`, passes against a run log that is absent, idle, or shows a live session start no `claude`. The card names the next `factory run`. `factory run --max 1` in another clone then posts a reply, and a pass puts it on the card. With discussions off, the card says no session answers.

### Stage 2: requests, priority and parking (AC-3, AC-4)

- A card in Requests with no `Factory id` and an empty `State`, created on or after `relay_from` and at least `quiet` ago, is a request. Its author is the last to move it there, else its creator. The text is its title, a blank line and its description. The bridge posts `/request` with the card's id as `key`, comments the link, and sets the card's `State` to `requested`, or `not requested` with the reason. That field is why it is asked once. The card stays where it is, the person's to delete; the item gets a card of its own.
- Inbox on: the issue's body ends with `<!-- factory:board <key> -->`, and the route answers an issue that already has it.
- Inbox off: the bridge sends `sessions=no` unless `start` is true, and the route then answers 409. With `start`, it first sets `State` to `filing`; the route files in the background, one request after another, and answers 202. Later passes send `asked=yes`, which never starts a session: 202 while it runs, then the item's id or the failure, or 410 when the dashboard restarted meanwhile. The card says which. A request is therefore never paid for twice, and may be lost with the card saying so.
- A card whose priority differs, or that stands in Parked when its state's column is another, is read with `GET /activity/{taskId}`. If a listed account made the last such change, the bridge calls the route with that event's id as `key`, comments the result, and then puts the card back. If the bridge itself did, the repository changed and the card is only written. Any other account's change is put back with `Not done`. Kaneo's `urgent` is `critical`; `no-priority` is refused by the bridge.
- `internal/bridge/act.go`; `internal/dashboard/steer.go` and `dashboard.go` for the keys, the background filing, and `Serve` waiting for a session it started.

Tests: AC-3 with the inbox on, passes repeated and cut short, one issue; with it off, with and without `start`, counting `claude` runs. AC-4: a priority and a drag, passes repeated and cut short at each write, one branch and one pull request each; a claimed item's 409 on its card; the card's value unchanged until the change is pushed to the base.

### Stage 3: starting the step (AC-5)

- `internal/runner`: `ReplyWait(id, issue)`, the word and sentence of why a reply may not start now, and `Reply(id, issue)`, which runs it. In order: not owed; the pause on the base after a fetch; any session `Running` in the log; a stuck reply with no new comment; a refused session whose reset is still ahead; the budgets; the usage limits. `Run`'s own budget check and this one call the same helper.
- The dashboard's `/reply` route runs both under one lock, the step in the background, so a second request answers `busy` before the start line is written. `Serve` waits for it at SIGTERM.
- The bridge, for a repository with `start`: after relaying, it asks for one reply, on the lowest issue whose `state` is `reply-owed` and whose `owed_at` is at least `quiet` ago. This includes a comment written on GitHub. `stuck` goes on the card; every other reason is one line on stderr. After a pass that relayed something or met a younger comment there, the next pass starts after `quiet`, not `interval`.
- The docs and views: `docs/bridge.md`, `docs/architecture/scenarios/T-152.md` and the rows named below.

AC-5's test sets `quiet` and `interval` to seconds and runs the loop against a real dashboard with a fake `claude`: two comments give one session and one reply on the card. A start line with the test's own pid, and `.claude/factory-paused` on the base, each give none until removed. Table tests in `internal/runner` cover every reason in `ReplyWait`.

## Decisions to record

Ids from `make next-id P=D` at the build (D-283 while planning). All `proposed`, every point the agent's choice.

**A. The bridge writes through the dashboard only, and every write can be asked twice**

1. The dashboard relays a comment, opens an issue, lists the threads and starts a reply. The bridge still has no clone and no forge credential.
2. Each request carries the Kaneo id of the comment, card or change it comes from. It is kept where the result is: in the GitHub comment, the issue's body or the branch's name. The dashboard looks there before it writes.
3. A trusted author's `factory:covered` marker counts in an issue's body as in a comment, for the inbox and for discussions, so the issue the bridge opens is never there without it.
4. What the bridge must remember is in its own comments on the card.

Rejected: `gh` in the bridge (a second holder of the credential); opening the issue and commenting the marker after (an inbox pass between them files it); a table of what was relayed (a database).

Supersedes in part D-272 §1 (the marker in a comment only), D-065 §7 (a filing is waited for, when the bridge asks) and D-279 §3 (the clones' token only reads, where an account is listed).

**B. Nobody is heard until listed, and no word leaves the board until a day is named**

1. `kaneo.accounts` lists user ids, since a name can be changed. With none, the board only shows. The list covers requests, priorities and parking as well as comments, since all are done with the operator's account.
2. `relay_from` is set per repository. Requests need it too: their words become an issue.
3. An unlisted account, or a repository with no day, is answered on the card.
4. Only replies in the answer form come back.

Rejected: a yes or no switch (it would publish what was written before); naming the Kaneo account on GitHub.

Supersedes in part D-278's consequence that a person's own card is never touched: one in Requests is a request.

**C. The bridge starts sessions only where told, and the dashboard says when**

1. `start` is off by default. It is for a clone whose own run log is the one `factory run` writes, if there is one; never for a clone that receives a copied log. For this repository it stays off.
2. The dashboard decides at the moment of starting, by what holds `factory run`: the pause, the budgets, the usage limits, a stuck reply, a refusal's reset; and by any live session in the log.
3. It answers any reply owed there, also to a comment written on GitHub.
4. With the inbox off, a request is filed only under `start`, at most once.

Rejected: the points under "Rejected" in the item's Notes; the bridge running `factory step` (it would need the clone and would copy the runner's rules).

Consequences: a run between two sessions has no live start line, so a step may start then; the hold keeps two sessions off one item (D-194). Under `merge: self` an agreed change still waits for a `factory run` or `factory merge <ID>` (D-282).

Supersedes in part D-279 (the bridge starts nothing, and no step uses such a clone).

## Verification

- Each stage: `make lint`, `go test -count=1 ./internal/bridge ./cmd/factory-bridge ./internal/dashboard ./internal/state ./internal/tools ./internal/runner`, then `make lint test-fast`. `make check` before the branch is pushed.
- Stages 1 and 3 change what `status` and `run` rest on, so also `make test-fast FAST_PKGS="./cmd/factory/sessiontest ./cmd/factory/statustest"`.
- T-151's acceptance tests pass unedited: they are the proof that no listed account means no change.
- `go list -deps ./cmd/factory-bridge` names no package of this module but `internal/bridge`. `git diff --name-only origin/main` lists no `checks:` path.
- By hand: `curl` each new route of `bin/factory dashboard` on a fixture, with a wrong `Host` and with a foreign `Origin`: 403.
- Not verified before the merge: a real Kaneo, and the real GitHub answer for closed issues. `ship-notes.md` says so.

## For the build session

- Gotcha, "Decisions, steering and the dashboard": a check that must see a session run by its own process reads `runner.Running`; `Held` leaves out its own pid.
- Gotcha, same section: a keyed park or priority finds its pull request in any state; `publishPR` alone finds open ones only.
- An older `factory` elsewhere does not read the marker in an issue's body, and its inbox would file that issue. `docs/bridge.md` must say: update the factory's machine before listing an account.
- `docs/bridge.md` says today that nothing on the board reaches a repository, that the token reads only, and that no step runs in the clones. It must now cover: an account of the bridge's own, which T-151's guide did not ask for; how to find a user id (the `Not relayed` comment names it); the token's write access to Contents, Issues and Pull requests, of an owner, member or collaborator; what `start` needs (a model login, the toolchain, the clone's own run log); that a relayed word is readable by whoever reads the issues; that an agreed change waits for a run to merge it.
- Stale once built: the physical view's `factory-bridge` trust boundary, "The board" row and "Something that reads the factory from outside"; the process view's `factory-bridge` rows; `internal/bridge/pass.go`'s package comment; the development view's `internal/bridge` row; `README.md:16`; scenario T-151's guarantee that the bridge writes to no repository; process.md §4, where a covered marker is a comment.
- View budgets (D-264): the process view's "Filing", "A run", "One step" and "Failure and recovery" are near 12,000 bytes; "The dashboard" is at 7.4 KB, so write there. A package row holds 600.
- `deadcode` fails lint on what only a later stage calls: add each function in the stage that uses it.
- T-151's `door` and `fakeKaneo` report requests outside its contract as errors. The new tests need fakes of their own that wrap them, in files and names of T-152's, since the package shares one namespace.
- An engine a tool builds has no `LookupDiscussions` unless it is copied, and one with discussions off never has it (`cli.go:1325`): the routes list the issues themselves.
- The runner's fakes: a session's `claude` and `gh` come from `Runner.Environ`'s `PATH`, not the test's.

## Read first

- `docs/decisions/D-272.md`
- `docs/decisions/D-065.md`
- `docs/decisions/D-277.md`
- `docs/decisions/D-278.md`
- `docs/decisions/D-279.md`
- `docs/bridge.md`
- `docs/architecture/scenarios/T-151.md`
- `docs/architecture/scenarios/T-149.md`
- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/physical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#decisions-steering-and-the-dashboard`
- `docs/gotchas.md#testing-a-session-or-the-runner`
- `docs/gotchas.md#fixture-repositories-and-test-churn`
- `docs/gotchas.md#testing-an-adapter-or-a-fake-forge`
