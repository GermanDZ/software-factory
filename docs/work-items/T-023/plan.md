# T-023 plan: A shipped item whose pull request has unresolved review threads goes back to the build with the threads in its brief, and the fix goes to the tests judge

## Owner questions

None.

## Answers taken

- **Route, not gate.** The threads route the item the way a judge's `fail` does; nothing blocks the merge, and the engine adds no check (D-001, D-005 §5, D-029 §1).
- **The signal is unresolved review threads, not `reviewDecision`** (D-029, Consequences: one account cannot request changes on its own pull request).
- **A head pushed to an open pull request goes to the tests judge** (D-029 §2). This item ends the limit D-024's Consequences left standing; the decision that supersedes it is drafted below (D-A).
- **The calls the item left to the plan are the agent's, none is a D-005 case.** They change no scope, measure, budget, safety or privacy, and reach nothing outside the repository except replies on the repository's own pull request, which the item's scope already names (the build answers each thread). So `## Owner questions` is `None.` and each call is below, under Decisions to record, marked "(agent's choice)":
  - the state's name: `commented`, next `sf-build`;
  - the answer form: the reply's first line is `factory: fixed in <sha>` or `factory: no change: <reason>`;
  - who resolves: the reviewer only; a session never resolves a thread;
  - how "factory pr has updated the pull request" is read: its body's `## Tests judge` section says `It covers the pushed head (its code at <sha>)` for the branch's current code commit; the draft flag is not read;
  - a current `fail` on an open pull request reads `refuted` (the judge's route), not `built`;
  - an open pull request whose criteria are not all named (one stage of several shipped) skips the tests-verdict reads, as `tested` is only defined for a built item;
  - with no tests judge, an open pull request whose claim is a local branch with unpushed commits outside `items_dir` reads `built` (next `sf-ship`), so a review fix the build committed is not left unpushed at `shipped`;
  - the steps' `to` lists for AC-6 and AC-7.

## Facts

The item's claims hold against the code; checked here.

- The engine asks the forge for `number,state,url` only: `internal/state/state.go:891` (`GitHubPR`), into `PR{Number, State, URL}` at `internal/state/state.go:100-104`.
- An open pull request with work reads `Shipped` before any tests verdict is read: `internal/state/state.go:430-437` (`case open && !work: Filing`, `case open: Shipped`, then `case work && len(s.Missing) == 0 …: e.tested`). This is the D-024 limit and the BUG-006 gotcha (`docs/gotchas.md:18`).
- `Engine.tested` (`internal/state/state.go:536-578`) returns `Built`, `Verified` or `Refuted` and appends its own notes; reusing it for an open pull request gives AC-5 its stale/none cases for free.
- `nextStep` maps `Shipped` to `merge` (`internal/state/state.go:56`); `Names()` lists fifteen states (`internal/state/state.go:69-71`); a new state needs a constant, `Names()`, `nextStep`, a case in `Of`, the logical view's table, design.md's graph and `state_test.go` (`docs/architecture/logical-view.md`, "Extension points in the model").
- `LookupPR` is the only forge input of the engine (`internal/state/state.go:119`, `364-369`). `cmd/factory/main.go:119-134` sets it to `GitHubPR` unless `--offline`, whatever `forge:` says, both for the first engine and for the runner's `r.Engine` closure. Every other `state.New` caller passes `nil` (`internal/tools/claim.go:72`, `:179`, `internal/runner/runner.go:399`, the runner tests).
- `factory pr` labels the head with its last commit outside `items_dir`, `git rev-list -1 <head> -- . :(exclude)<items_dir>` (`internal/tools/pr.go:49-53`), and writes the Tests judge section with `h := "the pushed head (its code at " + short(code) + ")"` (`internal/tools/pr.go:369`), so a covering verdict's section reads `… It covers the pushed head (its code at abc1234): outside …` (`internal/tools/pr.go:396`). The stale and none cases say `does not cover` and `No tests verdict covers` (`:381`, `:385`, `:394`); only a current verdict says `It covers`.
- `factory pr` updates an open pull request in place (`gh pr edit`, then `gh pr ready` or `ready --undo` by the draft rule) and drafts when the gate, the smoke, the tests verdict or a row is not green (`internal/tools/forge.go:127-156`, `internal/tools/pr.go:100`). D-024 §1's draft rule reads the verdict at the head it pushes with `Engine.OwnWorkUnchangedSince` (`internal/tools/pr.go:357-404`), the same rule `tested` uses: the two still agree after this item.
- A pull request can be a draft for a red gate or smoke while a passing verdict covers its head (`internal/tools/pr.go:100`). Reading "still a draft" as "not yet updated" would keep such an item `verified`, next `sf-ship`, after every ship: the reason the draft flag is not read.
- The ship step runs `factory done` before `factory pr` (`steps/ship.md`, steps 5 and 6), and `Of` counts `status: done` only with no open pull request (`internal/state/state.go:390`); an item sent back by review carries `status: done` on its branch until the merge, and nothing in this plan changes that.
- The claim is the local branch when it is strictly ahead of its remote (`internal/state/state.go:240-246`); the build does not push ("Don't push; the ship step pushes after the gate", `steps/build.md`). So a review fix the build commits is read from the local branch, the pull request's lookup by branch name still finds it open, and with the tests judge running its verdict goes stale: `built`, next `sf-judge-tests`, with no new rule.
- `runner.Step` counts a step done at a `to` state once its own skill is no longer next, and at a `back` state that differs from the start (`internal/runner/runner.go:222-235`). Steps today: build `from: [ready, claimed, planned, building, refuted]`, `to: [built]` (`steps/build.md:8-9`); ship `from: [built, verified]`, `to: [shipped, done]`, `back: [built]` (`steps/ship.md:8-10`); judge-tests `from: [built]`, `to: [verified, refuted]` (`steps/judge-tests.md:8-9`). `TestStepsMatchTheGraph` (`steps/steps_test.go:148`) fails on a `from`/`to`/`back` that is not a state.
- `brief.Build` prints every note under "Where the item stands" (`internal/brief/brief.go:135-137`), and `factory status` joins them into DETAIL (`cmd/factory/main.go:532`); refuted findings travel this way, capped by `findingNotes` at ten (`internal/state/state.go:529`, `583-592`).
- `outcome.GitHub` runs `gh api graphql -F owner={owner} -F name={repo} -f query=…` from the repository root (`internal/outcome/outcome.go:64-77`); the threads query follows the same form.
- The ship tests' fake `gh` answers `pr list` with objects that have no `state` (`cmd/factory/ship_test.go:810`), so their engine never reads a pull request as open, and exits 0 on any `api` call (`:813`). The state tests build adapters with no `Judges` (`internal/state/state_test.go:67`), so `Runs("tests")` is false there and the existing "an open PR with the work is shipped even when the branch says done" case (`internal/state/state_test.go:184-191`) keeps passing.
- `tools/process/architecture_test.go:103` fails when a state in `state.Names()` is not named in `docs/architecture/logical-view.md`. `docs/architecture/README.md:32` and `docs/architecture/logical-view.md:103` say "fifteen states".

Invariants kept (logical view and process view, "For the next milestones"): a new state is derived on every read from the forge and git, never stored; the engine runs no repository command; judge after, by state (`runner.Step` unchanged); stateless processes. Extension points used: "A state" (logical view), "A forge: `state.PRLookup` and its choice in `cmd/factory`" (logical view), and a step's `to`/`back` (process view, Judges row).

## Stages

### Stage 1: an open pull request is judged and shipped again before it reads shipped (AC-5, AC-6)

Changes:
- `internal/state/state.go`: `PR` gains `Body`; `GitHubPR` asks for `number,state,url,body`. In `Of`, `case open && work` replaces `case open: Shipped` with `e.openPR(&s, pr, ref, id, criteria, it)`, which, when every criterion is named (as `tested` requires) and the adapter runs `tests`: returns `tested`'s state unless it is `Verified` (AC-5: none or stale is `built`, next `sf-judge-tests`; a current `fail` is `refuted`); at `Verified`, returns `Verified` with a note ("the pull request does not name this head yet: factory pr updates it") unless the body's `## Tests judge` section says `It covers the pushed head (its code at <sha>)` with `<sha>` a prefix of `rev-list -1 <ref> -- . :(exclude)<items_dir>` (AC-6). With no tests judge: `built` (next `sf-ship`) when `ref` is a local branch strictly ahead of `origin/<name>` with a difference outside `items_dir`, else `Shipped`. Otherwise `Shipped`. The phrase lives once in `state` (`state.CoversHead(code string) string`) and `testsSection` in `internal/tools/pr.go` uses it, so the writer and the reader cannot drift.
- `steps/judge-tests.md`: `to: [verified, refuted, shipped]` (a judge re-run with no code change on an updated pull request ends at `shipped`). `go test ./steps -update`.
- Docs in the same commits: the logical view's table and `Of` precedence paragraph (`built`, `verified`, `shipped`), design.md's graph and table, scenario 16 (a step for an open pull request) and scenario 6, the process view if it names the shipped read; delete the gotcha "A fix pushed after the ship step opened its pull request can't be re-judged" and say in its place, under the same heading, what the route is now. Write D-A.

Tests (each reaches the system through a real git repository; the state tests through `Engine.Of` with a `PRLookup` returning the body, the CLI ones through the built binary with a fake `gh` first on `PATH`):
- `internal/state/state_test.go`, new `TestAnOpenPullRequest`: "T-023 AC-5: with the tests judge running, an open pull request whose head no passing verdict covers reads built, next sf-judge-tests, whatever its threads" (no verdict; a stale one after a code commit; a `LookupThreads` returning an unrouted thread once stage 2 adds it, which stage 2 extends); "T-023 AC-6: an open pull request whose head a passing verdict covers reads verified, next sf-ship, until its body's Tests judge section names that head, then shipped" (a body naming an older code commit, a draft body with "No tests verdict covers", then a body from `state.CoversHead(code)`); and "with no tests judge an open pull request reads shipped as today; an unpushed code commit on its local branch reads built, next sf-ship".
- `internal/runner/runner_test.go`: "T-023 AC-6: factory step on a built item with an open pull request runs the judge and counts it done at verified, shipped or refuted" with the fake claude committing a verdict, as `TestASessionThatSendsTheItemBack` does.
- `cmd/factory/ship_test.go`: the existing pr tests keep passing; add one asserting the body of a covered head contains `state.CoversHead` of the code commit, so a rewording of `testsSection` fails it.

Leaves alone: the forge's threads, the build and ship step prose, `factory pr`'s draft rule (it reads the same verdict by the same rule), filing (`open && !work`).

### Stage 2: unresolved review threads route a shipped item to the build (AC-1, AC-2, AC-3)

Changes:
- `internal/state/state.go`: a state `Commented Name = "commented"` ("pull request open with review threads to answer"), in `Names()` after `Shipped`, `nextStep[Commented] = "sf-build"`. Types `Thread{ID, Path string; Line int; Comments []Comment}` and `Comment{Author, Body, URL string}`; `ThreadLookup func(number int) ([]Thread, error)` (unresolved threads only); `Engine.LookupThreads`, set after `New`, nil by default. `GitHubThreads(root)` runs `gh api graphql -F owner={owner} -F name={repo} -F number=<n> -f query=…` asking `reviewThreads(first: 100) { nodes { id isResolved path line originalLine comments(first: 100) { nodes { author { login } body url } } } }` and keeps the unresolved ones (`line`, else `originalLine`). An `answerRe` (`(?i)^factory: (fixed in [0-9a-f]{7,40}\b|no change: \S)` on the last comment's first non-blank line) tells an answered thread from an unrouted one.
- In `openPR`, wherever it would return `Shipped` (after stage 1's reads, so with the judge running only when a passing verdict covers the head and `factory pr` has named it): with `LookupThreads` set, ask for the threads; none open: `Shipped` with no note (as today); some open: a note `review threads: <n> open, <m> answered`; any unrouted: `Commented`, then one note per unrouted thread, capped at ten as `findingNotes` does: `review thread <id> at <path>:<line>: <author>: <text>` for each comment after the thread's last answer (every comment when none), the text on one line and cut at 1000 bytes with `… (<url>)`. A lookup error is a note (`review threads lookup failed: …`) and the item reads `Shipped`.
- `cmd/factory/main.go`: one helper builds the engine for both the command and `r.Engine`, and sets `LookupThreads = state.GitHubThreads(repo)` only when not `--offline` and `a.Forge == "github"` (offline, or `forge: none`, nothing changes).
- Docs in the same commits: logical view's table, precedence paragraph and "fifteen" (sixteen), README's "fifteen states", design.md's graph and table, the process view's "Reading the state" diagram (one `gh api graphql` per open pull request whose head is covered) and its Known limits (100 threads, 100 comments each; one more call per such item), physical view if it lists forge calls, a new scenario 22 ("A review thread on an open pull request sends the item back to the build") replacing the planned row in scenarios.md. Write D-B.

Tests:
- `internal/state/state_test.go`, new `TestReviewThreads` through `Engine.Of` with a `LookupThreads` fake: "T-023 AC-1: an open pull request with an unrouted thread reads commented, next sf-build, and its notes count open and answered threads; with none unrouted it reads shipped; with no thread lookup it reads shipped"; "T-023 AC-2: a thread whose last comment is an answer counts as answered and does not route; a comment after the answer routes it again; a resolved thread is not counted".
- `cmd/factory/cli_test.go` (or a new `review_threads_test.go` in `cmd/factory`): the built binary with a fake `gh` first on `PATH` that answers `pr list` with an open pull request (and a covering body) and `api graphql` with threads, and fails on anything else: "T-023 AC-1: factory status shows a commented item and counts its open and answered threads; with --offline, or forge none, it reads shipped" (the forge-none adapter's fake must also log that `api graphql` was not called); "T-023 AC-3: factory brief for a commented item carries each unrouted thread's file and line, author and text".
- Extend stage 1's AC-5 test with an unrouted thread on a head no verdict covers: still `built`.

Leaves alone: the build and ship prose (stage 3), comments outside threads, the review decision, resolving.

### Stage 3: the build answers the threads and the steps end where their sessions can (AC-4, AC-7)

Changes:
- `steps/build.md`: `from` gains `commented`; `to: [built, shipped]`. A paragraph beside the refuted one: if the item reads `commented`, the threads in the notes are the whole job; fix each test-first or decide that nothing changes; reply on each thread, after the fix's commit, with a reply whose first line is `factory: fixed in <sha>` (the commit that addresses it) or `factory: no change: <reason>`, through `gh api graphql` `addPullRequestReviewThreadReply` with the thread id from the note; never resolve a thread (the reviewer does); run `/code-review` on the fix commits only; don't push. A fix leaves the item `built` (the judge, then ship, which updates the same pull request); answers with no change leave it `shipped`.
- `steps/ship.md`: `to: [shipped, done, commented]`; one sentence that a ship from `verified` with an open pull request updates that pull request through `factory pr`, and that the item may read `commented` after it when a thread was written meanwhile.
- `go test ./steps -update`; the process view's Judges row (the runner counts build done at `built` or `shipped`, ship at `shipped`, `done` or `commented`), scenario 22's runner steps. Write the gotcha this route leaves (below). Remove the planned-scenario row if stage 2 did not.

Tests:
- `steps/steps_test.go`: "T-023 AC-4: the rendered build step tells a session sent back by review to answer each thread with factory: fixed in <sha> or factory: no change: <reason>, and to leave resolving to the reviewer" (renders `sf-build` and asserts on the text, as `TestTheShipStepSendsAnUnjudgedFixBack` does).
- `internal/runner/runner_test.go`: "T-023 AC-7: a build started at commented counts done at built or shipped, and a ship started at verified counts done at shipped or commented; neither is retried" with a fake claude that commits a fix (built), or makes the threads answered (shipped), and a `LookupThreads` fake; plus a build started at `commented` that leaves it `commented` is retried.

Leaves alone: the engine (no change to `Of` here), D-024's ship `back: [built]`.

Each stage merges on its own in this order. After stage 1 the D-024 limit is gone. After stage 2 alone a `commented` item's brief carries the threads but `factory step` retries its build as stuck (the build step does not start from `commented` until stage 3); a session started by hand from the brief works.

## Decisions to record

### D-A — An open pull request goes back to the tests judge, and to ship, until factory pr names a head a passing verdict covers (stage 1)

**Context**: D-024's Consequences left an open pull request `shipped` whatever was pushed to it; D-029 §2 ends that in T-023.

**Decision** (agent's choice, from D-029 §2):
1. With the tests judge running and every criterion named, an open pull request with work reads as `Engine.tested` reads the branch: no current verdict is `built`, next `sf-judge-tests`; a current `fail` is `refuted`, next `sf-build`, its findings the notes (the item's AC-5 says `built`; a current `fail` is a verdict that covers the head, and its route is the build's).
2. A current `pass` is `verified`, next `sf-ship`, until the pull request's body names that head as covered: its `## Tests judge` section says `It covers the pushed head (its code at <sha>)`, `<sha>` a prefix of the branch's last commit outside `items_dir`, the label `factory pr` already writes (D-024 §2). The phrase is one function in `state`, used by `pr` and read by the engine. Then the item reads `shipped` (or `commented`, D-B). The draft flag is not read: a pull request drafted for a red gate or smoke has been updated, and reading it as not would send it to ship on every read.
3. An open pull request whose criteria are not all named (a stage of several) reads as before.
4. With no tests judge, an open pull request reads `shipped` as before, except when its claim is a local branch with commits outside `items_dir` that its remote lacks: then `built`, next `sf-ship`, so a fix committed after the pull request opened is shipped, not left unpushed.
5. The tests judge's step counts done at `verified`, `refuted` or `shipped`.

**Consequences**: a fix pushed to an open pull request costs a judge session and a ship session. A base merge with code after `factory pr` reads `verified` again (the label moves), so ship runs once more to update the body. The BUG-006 gotcha is gone.

**Supersedes**: D-024's last Consequence ("an open pull request keeps the item `shipped`").

### D-B — Unresolved review threads route a shipped item to the build; a session answers each in a fixed form and never resolves one (stages 2 and 3)

**Context**: D-029 §1; the item's Notes left the state's name, the answer form, who resolves, and the steps' `to` to the plan.

**Decision** (agent's choice):
1. Where an open pull request would read `shipped` (with the judge running, only once D-A §2 holds), the engine asks the forge for its unresolved review threads (`gh api graphql`, `reviewThreads`, first 100, 100 comments each), only with `forge: github` and online. A thread is answered when its last comment's first non-blank line is `factory: fixed in <sha>` or `factory: no change: <reason>`; the engine does not check the sha. Any unanswered (unrouted) thread makes the item `commented`, next `sf-build`, with a note counting open and answered threads and one note per unrouted thread (id, path:line, each comment since the last answer with its author, at most ten threads). With open threads all answered it reads `shipped` with the count note. A failed lookup is a note and reads `shipped`. A resolved thread is not read.
2. The form, not the author, tells an answer: the owner and the sessions are one account here.
3. A session never resolves a thread; the reviewer does (kaze FD-001). A thread answered and never resolved stays counted as answered.
4. The build starts from `commented` and counts done at `built` or `shipped` (`to: [built, shipped]`); the ship counts done at `shipped`, `done` or `commented`. `runner.Step` is unchanged.

**Consequences**: one more forge call per open pull request whose head is covered. A review round costs a build, a judge and a ship session, bounded by `factory run`'s `--max` and `--budget` (D-029). A comment that is not on a thread, and the review decision, route nothing. A reply in the form that does not fix anything leaves the item `shipped`: the reviewer reads it, as the form puts the reason in front of them.

**Supersedes**: nothing.

## Verification

- Each stage: `go test -count=1 ./internal/state ./internal/runner ./steps ./cmd/factory ./tools/process`, then `make check` (lint, test, build, the architecture and skills drift tests).
- Stage 1: `bin/factory status --all` on this repository still reads every in-flight item as before; an open pull request of this repository (if one is open with a covered head) reads `shipped`.
- Stage 2: with a real open pull request carrying a test thread, `bin/factory status` shows `commented` and the counts, `bin/factory --offline status` shows `shipped`, and `bin/factory brief <ID>` shows the thread. Run `gh api graphql` with the query by hand once to see the real shape matches the fake's.
- Stage 3: `bin/factory brief <ID>` for a `commented` item renders the build step with the answer form; `make skills` leaves no drift.

## For the build session

- **The fake `gh` must fail on a call it does not know** (gotchas.md, "Reading the forge"). The ship tests' fake exits 0 on any `api` call (`cmd/factory/ship_test.go:813`) and answers `pr list` with no `state`; it never reads a pull request as open, so it stays valid, but a new test that needs an open pull request needs its own fake, answering `pr list` with `state: OPEN` and `body`, and `api graphql` with threads, and failing on the rest.
- **`{owner}` and `{repo}` are resolved by `gh` from the checkout's remote**; the fake sees them literally. Assert on the query text, not on the values.
- **`gh pr list --json body` returns the whole body**; this is per item with a branch already (one call each), so no new call, but keep it out of notes.
- **The `It covers the pushed head` phrase is now read by the engine.** Move it into `state.CoversHead` and use that in `internal/tools/pr.go:369`/`:396` in the same commit, or the reader and writer drift.
- **Stage 1 changes `Of`'s precedence paragraph in the logical view** ("then (with a branch) open pull request, work and named criteria, the tests verdict…"); fix it, not only the table.
- **Docs that go stale with this item**: `docs/gotchas.md:18` (the BUG-006 limit; delete it in stage 1), the "Pull request reviewer / Review comments" row of `docs/landscape.md:94` says "no route (T-023)" (update to the state's name when stage 2 lands), the planned-scenario row `docs/architecture/scenarios.md:593`, "fifteen states" in `docs/architecture/README.md:32` and `docs/architecture/logical-view.md:103`, design.md's graph and table, D-029's Consequences name "two more states" (leave D-029 as is; it is not accepted yet, and the decisions record the names).
- **A gotcha to write in stage 3**: a review fix the build commits is read from the local branch until ship pushes it; `factory status` from another clone sees the item `commented` (or `shipped`) until then. And: replies name a sha that is not on the forge until ship pushes.
- **An item sent back by review carries `status: done` on its branch.** `Of` only counts `done` with no open pull request; don't let the new reads run before the `status` switch moves on (they don't: they sit in `case open && work`).
- **D-024's draft rule is unchanged**; check the pr tests that name "covers the pushed head" still pass after the phrase moves.

## Read first

- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/scenarios.md#16-a-built-item-is-judged-before-ship`
- `docs/architecture/scenarios.md#planned-scenarios-not-built-yet`
- `docs/design.md#the-graph`
- `docs/gotchas.md#reading-the-forge`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-024.md`
- `docs/decisions/D-029.md`
