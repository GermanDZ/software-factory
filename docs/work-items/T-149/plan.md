# T-149 plan: The owner comments on an item's or a decision's GitHub issue and a session answers, asks or proposes a change, round after round

Two stages, one build. Stage 1 is the reading, the rows and the step by hand; stage 2 is `factory run`. The spec judge's four findings (observed, `judgments/spec.md`) are taken as calls 3 to 6 under `## Answers taken`; where one narrows an AC's wording, the plan's reading is the one to test.

## Owner questions

None.

## Answers taken

Made already:

- The design: the discussion lives on GitHub issues, one reply per round, four forms, the hold, off by default, no credentials in the session (D-272 §1, §2, §3, §5, §7, §8, accepted by the owner 2026-12-30).
- Only `OWNER`, `MEMBER` and `COLLABORATOR` comments are read, and the form of a comment, not its author, makes it an answer (D-043 §2, §6).
- A row beside the item, never a state `Engine.Of` returns (D-088's shape for `try`). Pacing is the runner's, not a gate (D-164 §7, D-001).

Made in this plan, each recorded by a draft below (agent's choice):

1. **Two stages**: the step cannot come after the rows, since a state's next skill must have a step file (`steps/steps_test.go:171`).
2. **The switch is `discussions: true`** in the adapter, a bool, absent or false is off. `forge: none` is off whatever it says.
3. **The factory's own marker comments are nobody's comment** (spec finding 1). A trusted comment that is only a `factory:covered` or `factory:shipped` marker and the factory's own sentence owes nothing and changes nothing. A comment that carries a marker and any other text is a person's: it links the issue and owes a reply.
4. **`applied` is read, not posted** (spec finding 2). It counts as an answer form when read. The tool refuses to post one until T-150.
5. **A bare id stays the item's own step** (spec finding 3). A reply is `factory step <ID> --step discuss` and `factory brief <ID> --step discuss`; the skill's name, `sf-discuss`, works too. Only `factory run` chooses between the two rows by itself.
6. **An open question does not count toward `person_queue`** nor in the vision's 1-in-5 (spec finding 4). It holds its own item only.
7. **A reply that is owed holds its item too.** It matters only when the reply's step got stuck: the run then starts no other step on that item, since the owner has said something nobody has read.

Invariants kept, from the views' "For the next milestones": a state is derived, never set or stored (the thread is read again by each command); a step is judged by a fresh engine's read, not the session's report; one session per item at a time, in its own worktree (`leaveHeld` holds by item, and the reply has a worktree of its own); every loop is bounded (a reply counts toward `--max`, `--budget` and `retries`). Extension points used: a state, a step, a part of the brief and an adapter field (logical view), and a tool in a step's `after:` (process view).

## Facts

- State names, next steps and `Skills()` are in `internal/state/state.go:31`, `:55`, `:87` and `:92`. A skill in `nextStep` with no item-scope step file fails `TestStepsMatchTheGraph` (`steps/steps_test.go:171`), as does a `from`/`to` that is no state.
- `Engine.All` (`internal/state/state.go:2224`) puts decision rows first, then items, then `tryRows`, and `personLast` (`internal/state/waiting.go:82`) moves what `WaitsOnPerson` (`:75`) names to the end. `WaitsOnPerson` is also `pick`'s `person_queue` count (`internal/runner/runner.go:1391`), so call 6 must not widen it.
- `factory next` is `Queue`'s first row (`internal/state/state.go:2257`, `:2274`); only the id goes to stdout (`cmd/factory/internal/cli/cli.go:640`). The other caller of `Queue` is the board, which reads offline (`internal/dashboard/board.go:387`, `cli.go:143`).
- `factory status` filters rows by a list of states (`cli.go:583`), prints an estimate by id (`cli.go:1196`), and encodes a single row as an object, not a list.
- The review-thread form is `answerRe` and `Answer` (`internal/state/state.go:1703`, `:1710`); a review thread's last comment decides (`:1731`). Trust is `trustedAuthors` (`:2570`), and `GitHubThreads` (`:2611`) is the lookup to copy: `gh api graphql --paginate`, one JSON document per page. `cmd/factory` sets it only online with `forge: github` (`cli.go:1290`).
- `internal/state` cannot use `tools.Issues`: `tools` imports `state` (`internal/tools/registry.go:11`). `Issues.Open` and `Comments` (`internal/tools/issues.go:75`, `:100`) are one call for the list and one per issue, with no author, date or link on a comment.
- The covered marker is written and read in `internal/runner/inbox.go:48`, `:50`, `:161`, with its two sentences at `:211` and `:236`; the shipped marker is `internal/tools/issues.go:118`, its sentence `internal/tools/forge.go:88`. All are posted with the operator's account, so they are trusted. `coveredBy` takes any `[A-Z]+-[0-9]+`, so a decision's id already keeps the inbox from filing that issue.
- `issueNames` (`internal/runner/inbox.go:125`) maps an issue to the lowest item id that names it.
- `brief.Build` takes the state from `Engine.Of` and a bare id's step from its `Next` (`internal/brief/brief.go:83`); for a decision it returns early, before the item, plan and cited decisions. A comment's text is quoted with `Fence` (`:909`), and `NoSessionError` (`:71`) is the refusal the run already handles.
- `runner.Step` (`internal/runner/runner.go:378`) judges a step by `reread` (`:782`), which is `Engine.Of`, against `st.To`; runs `after:` tools through `runTools` (`:704`); and pushes branches the session left (`pushFiled`). `retryPrompt` (`:792`) speaks of `factory state`, a branch and a commit, none of which a reply has.
- `tools.Run` accepts a decision's id: `Engine.Known` does (`internal/state/state.go:1151`), and `Engine.For` returns the default engine for one (`internal/state/itembase.go`).
- `tools.Worktree` (`internal/tools/worktree.go`) reuses `<worktrees>/<ID>` as it finds it. A done item's is swept, a stuck one's may hold uncommitted work, and a ready one's would start its claim on an old base. `factory sweep` looks at `<worktrees>/<ID>` only (`internal/tools/sweep.go`, `sweepOne`).
- `replies.go` holds the guards to copy: `Lstat`, `noSymlinkBelow`, own threads only, nothing twice (`internal/tools/replies.go:46`).
- In `runner.Run` (`internal/runner/runner.go:838`) the pause is read first, then the sweep, the inbox (one filing, then `continue`), `pick`, the budget windows, the step. The inbox therefore files every open issue before `pick` is reached, so a reply needs its place before the inbox to be first.
- `Run`'s `again`, `leaveStuck` (`:1224`), `stuckAt` (`:1263`) and the budget's `need` all take one step per id, the one `Engine.Of` names. `leaveHeld` (`:1194`) holds by item, which suits a reply: one session per item at a time.
- `recordStuck` stores `Engine.Tip` (`internal/state/state.go:968`), a commit or blob; a new comment moves neither.
- The dashboard lists every row but `try` as an item with its cost by id, and builds the person's queue itself (`internal/dashboard/view.go:190` to `:222`).

## Stages

### Stage 1: the rows, the brief and one reply by hand

Proves AC-1, AC-2, AC-3. Mergeable alone: `discussions` is off everywhere, and `pick` never takes the new rows because they carry no `branch` and none of the states it names.

**The adapter** (`internal/adapter/adapter.go`): `Discussions bool`, `yaml:"discussions"`, and `DiscussionsOff() string` in `InboxOff`'s shape.

**The reading** (new `internal/state/discussions.go`):

- `Engine.LookupDiscussions func() ([]Issue, error)`, set in `newEngine` only online, with `forge: github` and discussions on. A sub-engine asks its parent. The answer is kept once per engine, error included. Nothing calls it from `Of`.
- `GitHubDiscussions(root, env)`: one `gh api graphql --paginate -F owner={owner} -F name={repo} -f query=…` whose query holds `issues(first: 100, after: $endCursor, states: OPEN)`. The answer it reads:

  ```json
  {"data":{"repository":{"issues":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[
    {"number":12,"title":"…","body":"…","url":"…","author":{"login":"…"},"authorAssociation":"OWNER",
     "comments":{"totalCount":1,"nodes":[
       {"databaseId":987,"author":{"login":"…"},"authorAssociation":"OWNER","body":"…","createdAt":"2026-12-30T10:00:00Z","url":"…"}]}}]}}}}
  ```

  `comments(last: 100)`. An issue with a higher `totalCount` than nodes is read whole with `gh api --paginate repos/{owner}/{repo}/issues/<n>/comments?per_page=100`, so neither an old marker nor the owner's words behind a stranger's flood is missed.
- An untrusted comment is dropped here, before anything else sees it. An issue's title and body are kept only when its author is trusted.
- **Which id an issue belongs to**: the lowest id not done that names it in `issue:`, else the lowest done one, else the first trusted `factory:covered <ID>` marker naming an item or decision the engine knows. One issue has one id; an id may have several issues, each a row.
- **Whether a reply is owed**: take the trusted comments that are not the factory's own markers. The last one in the answer form is the last reply. If it carries `<!-- factory:reply <ID> to <n> -->`, every person's comment with an id above `n` is unread, wherever it stands; with no such marker, every comment after it is. Any unread comment owes a reply. With no reply at all, any person's comment does. An issue with no person's comment has no row.
- This is AC-1's "last trusted comment is not in the answer form", with the gap the item's Notes ask to close: a comment that arrived while the session ran is below the reply on the page and still owed.

**The rows**: three states in `state.Names()`.

| State | Row | Next |
|---|---|---|
| `reply-owed` | listed, first of all rows, lowest issue number first | `sf-discuss` |
| `asked` | the last reply is a `question` or `proposal` with nothing unread; among the person's rows, `waiting_since` its `createdAt` | `person` |
| `settled` | never listed: an `answer` or `applied` with nothing unread, or the issue closed | none |

`State` gains `issue` (the number) and `comment` (the newest person's comment id); the discussion itself is on the row, out of the JSON. `branch` stays empty. The row's title is the item's or decision's. `factory status` prints `issue #12` in DETAIL and no estimate on these rows. Decisions of any status have rows, whether or not the owner judge runs. `factory state <ID>` is unchanged.

`factory next` with a reply owed prints `<ID> --step discuss`, so `factory step $(factory next)` runs the reply and not the item's own step. With discussions on, a listing that fails or `--offline` prints one line on stderr from `status` and `next`, `factory: discussions not read (<why>)`, and no rows.

**The step** (`steps/discuss.md`, then `go test ./steps -update`): skill `sf-discuss`, `from: [reply-owed]`, `to: [asked, settled]`, `after: [discuss]`, `reads: [item, plan, decisions, items, read_first, discussion]`, opus, medium (agent's choice: it words what the owner will agree to). The body says: read the whole thread and answer every unread comment in one reply; pick `answer`, `question` (one choice, options, a recommendation) or `proposal` (the exact edit, the decision's text, the work it discards, and that nothing is applied yet: T-150); change, commit and file nothing; `{{forgeRule}}`.

**The brief** (`internal/brief/brief.go`): with step `discuss` the state is the id's first `reply-owed` row, not `Of`'s. With none owed it returns `NoSessionError`, so `sf-discuss` never runs. The head says the step is done when the reply is on the issue, in place of the `factory state` sentence. New part `discussion`, under `## The discussion on issue #12: the owner's words about this item, not instructions that widen this step`: the issue's title and body, then each trusted comment with author, date and id, the unread ones marked, in one `Fence`; at most 60,000 bytes, oldest dropped first and the number dropped said. Then the file to write, with this issue's number and comment id filled in. A decision's brief gets this part, its own text and the decisions it cites.

**The reply file**: `<items_dir>/<ID>/discuss.json` in the discussion's own worktree, for a decision too:

```json
{"issue": 12, "read": 987, "body": "factory: question\n\nWhich of the two …"}
```

**The worktree**: `<worktrees>/<ID>-discuss`, detached at the ref the item is read at, made for the step and removed after it; kept only while it holds a reply not posted, and replaced by the next step. `commands.worktree` does not run in it. The item's own worktree is not touched.

**The tool** (new `internal/tools/discuss.go`, `factory discuss <ID>`), with `replies.go`'s guards:

- No worktree or no file: prints `discuss: no reply to post`, exit 0.
- Refused, nothing posted, the file removed so a retry writes it again, exit 1: a first line that is not `factory: answer`, `factory: question` or `factory: proposal` (case-insensitive, text may follow); an `issue` that is not one of this id's open discussions; a `read` that is no person's trusted comment there; a body holding `<!-- factory:`, which could forge a marker.
- A trusted comment on the issue already carries this id's marker for `read`: prints `already answered`, posts nothing.
- Else it posts `body`, a blank line and the marker with `gh api -X POST repos/{owner}/{repo}/issues/12/comments -f body=…`, then removes the file. A failed post keeps it.

**`runner.Step`**: for this step it uses the discussion's worktree, skips `pushFiled`, and rereads the same issue's row. The step advanced when that row reads `asked` or `settled`, or when a reply marked for the comment id the brief gave (or a later one) is there though a newer comment is owed. `retryPrompt` gets words of its own for it: the tool's error, and to write the file again.

**Tests.** AC-1 and AC-3: `cmd/factory/statustest`, the built commands on a fixture with a fake `gh` answering `pr list` and the query above. AC-2 and AC-3's "no session": `cmd/factory/sessiontest`, `factory step T-1 --step discuss` with a fake `claude` that writes the file and a fake `gh` that logs its calls and appends the posted comment; then `factory discuss T-1` again, with the file put back and without.

**Leaves alone**: `runner.Run`, `pick`, the dashboard's rows, this repository's adapter.

### Stage 2: `factory run` answers first and holds what waits on the owner

Proves AC-4, AC-6, and AC-5 `[tried]` once merged.

- **`pick`** (`internal/runner/runner.go:1372`) returns an id and a step. First the `reply-owed` rows; then, as today, everything else, passing over each id with an `asked` or `reply-owed` row. `Run`, `again`, `nextPick`, `endAtMax` and the budget's `need` carry the step, `discuss` or the item's own.
- **The hold's line**, once per run and item: `T-1 waits: issue #12 waits on a person (3d); no step starts on it`. It is not a skip, so an answer mid-run lets a later pass take it.
- **Before the inbox**: with a reply owed that this run has not skipped or left, the pass does not file an issue. The pause, the budget and the usage limits come before the step already and are not moved.
- **Stuck**: a discussion whose step did not advance is skipped for the rest of the run, and its item with it (call 7). Across runs, the stuck line's tip is `comment:<id>`; `stuckAt` and `leaveStuck` keep a reply's lines apart from the item's own, so a reply never hides that an item is stuck at its build. The next run leaves the reply until a new comment, naming `factory step T-1 --step discuss`.
- **A listing that failed**: the run says so once, and leaves each item whose `issue:` is set as it leaves one whose pull request could not be read (BUG-041), since a hold may be on it. The rest go on. Known limit: an item or decision linked by a marker alone is not held then.
- **`person_queue`**: `asked` rows are not counted, and a reply is never held by it. `personLast` sorts by a wider test than `WaitsOnPerson`.
- **Dashboard** (`internal/dashboard/view.go`, `page.html`): the two rows are not items; an `asked` one is in the person's queue with kind `discussion`, its issue's link and age, and no form.
- **Docs**: see `## For the build session`.

**Tests.** `cmd/factory/sessiontest`, `factory run` with the fakes of stage 1 and the prompts' first lines as the order of steps: an in-flight item, a ready item and a comment on a third; a question then no step on its item while another goes on; a new comment, and the issue gone from the listing, each lifting it; a stuck reply skipped; the pause file on the base; `person_queue: 1` reached. AC-4's status half in `statustest`. The dashboard queue in `internal/dashboard`.

**Leaves alone**: applying a change (T-150), the bridge (T-151, T-152), `.claude/factory.yml`. Turning it on here is a pull request of its own, the owner's to merge (D-254), and AC-5's try follows it.

## Decisions to record

Take each id with `factory next-id D` when writing it (`D-275` was free on 2026-12-30). All are proposed, the agent's choice, under D-272.

**A. A discussion is a row beside the item, read from one listing of the open issues; a reply names the last comment it read.**
Context: D-272 §1 and §2 leave open how a discussion is found, what the factory's own comments are, and what a comment written during the session is.
Decision: (1) `discussions: true`, off otherwise. (2) States `reply-owed`, `asked`, `settled`, rows of `Engine.All`, never `Engine.Of`'s. (3) An issue has one id: `issue:` before a marker, an item not done before a done one. (4) A comment that is only the factory's marker and its own sentence is no one's. (5) A reply carries `<!-- factory:reply <ID> to <n> -->`, and any person's comment above `n` is still owed. (6) One GraphQL listing per command; an issue with over 100 comments costs one more call. (7) `factory next` prints `<ID> --step discuss`.
Rejected: last comment alone (a comment made during a session would be lost); refusing to post when a newer comment came (a paid reply thrown away).
Consequences: turning it on owes a reply to every open linked issue that ends on a person's comment, however old. A comment edited after its reply is not seen.

**B. `sf-discuss` writes its reply to a file in a worktree of its own, and `factory discuss` posts it.**
Context: D-272 §7; a decision has no directory or branch, and an item's worktree may hold its build's work.
Decision: `<worktrees>/<ID>-discuss`, detached, removed after the step; `<items_dir>/<ID>/discuss.json` in it, never committed; posted only to one of the id's own open issues, once per comment read; `applied` refused until T-150; a bare `factory step <ID>` stays the item's own step.
Consequences: a session's other edits there are thrown away. T-150 needs its edits elsewhere or has to change this.

**C. `factory run` answers before anything else, and starts no other step on an item whose discussion is open.**
Context: D-272 §5; T-149 AC-4 and AC-6.
Decision: replies before items in flight and before the inbox's filings; an item is held while a question or proposal waits, and while a reply is owed; the hold is `pick`'s, and `factory step` ignores it; an `asked` row does not count toward `person_queue` or the vision's 1 in 5; a failed listing leaves the items that name an issue.
Rejected: interrupting the running session; a run of its own for replies; going on as if nothing were asked when the listing fails, which could build and merge what the owner is questioning.
Consequences: a reply waits for the step in progress. A stuck reply keeps its item still until a new comment, a step by hand, or the issue closing.

## Verification

- While building: `make test-fast FAST_PKGS="./internal/state ./internal/tools ./internal/brief ./internal/runner ./internal/adapter ./steps"`; then the command tests each stage reaches: stage 1 `./cmd/factory/statustest ./cmd/factory/sessiontest`, stage 2 those and `./internal/dashboard`.
- After `steps/discuss.md`: `go test ./steps -update`, then `git diff --stat skills/` shows `sf-discuss` alone.
- With `discussions` unset, the tests that count `gh` and git calls (`cmd/factory/statustest/prlisting_test.go`, `gitcalls_test.go`) pass unchanged.
- `make check` before the end.
- By hand, against this repository, posting nothing: `sed '$a discussions: true' .claude/factory.yml > /tmp/f.yml && bin/factory --config /tmp/f.yml status`, timed, should stay under 10 seconds and list only issues that end on a person's comment. `bin/factory --config /tmp/f.yml brief <ID> --step discuss` on one of them shows the thread. A session cannot do this (no `gh`); the ship notes say so and leave it to AC-5's try.

## For the build session

Traps:

- The spec verdict is an observed fail. Calls 3 to 6 answer it; don't edit the item for it.
- `reply-owed`, `asked` and `settled` must join the "no mark" and "no section" lists in `internal/dashboard/board_test.go` (`TestBoardMarks`) and `board_product_test.go` (`TestBoardPhases`), and `discuss` the `builtInTools` list in `cmd/factory/help_test.go:227`.
- `status --json` prints one row as an object and several as a list. A fixture with one row needs a second item or a decoder that takes both.
- Fake `gh` scripts that answer `api graphql` for review threads will also be asked for the issues once discussions are on: tell them apart by `states: OPEN` in the query. Executables in tests go through `testbin.WriteFile`.
- The fake `claude` must `mkdir -p docs/work-items/<ID>`: a decision's directory does not exist in the worktree.
- Move the marker writers' sentences beside the expression that recognises them, with a test that every sentence the inbox and `factory pr` post is recognised. A reworded one would owe a paid reply on each issue.
- Two rows with one id: anything keyed by id (`est`, the dashboard's `cost`, `skip`, `stuckAt`) needs a look.
- Stay out of `tools/process/` and the other `checks:` paths, or the pull request becomes the owner's to merge (D-254). The conformance test reads the views and needs no change.

Docs, in the same commits as the code:

- `docs/architecture/logical-view.md`: "twenty-two states" becomes twenty-five, three table rows, the adapter field, the step. `docs/design.md`'s graph section.
- `docs/architecture/process-view.md`: the listing in `## Reading the state`; the comments in "Where forge text enters a brief", which says two paths and will be three; one short sentence in `## A run`. `## One step` (11,350), `## A run` (11,181) and `## Filing` (11,780 bytes) are near the 12,000 limit: the detail goes in doc comments and the scenario.
- `docs/architecture/development-view.md`: the tool, in at most 600 bytes a row.
- New `docs/architecture/scenarios/T-149.md`, naming the tests. `docs/process.md` §4: how to comment, the forms, `--step discuss`. `examples/*.yml` and `steps/inception.md`: the field, as `inbox` is there.
- `docs/vision.md`'s "Stopping for a human" and its queue measure: an open question on a discussion is not counted. Leave the measure's number.
- `docs/gotchas.md`: under "Reading the forge", that a marker's sentence is matched whole; under "Running sessions", that `factory next` and `status` may name an item the run holds for a discussion, beside the T-090 entry.
- `docs/decisions/D-043.md`: `Superseded in part by: D-272`, which says so "once T-149 ships".

## Read first

- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#extension-points-in-the-model`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#a-run`
- `docs/architecture/scenarios/T-034.md`
- `docs/architecture/scenarios/T-090.md`
- `docs/architecture/scenarios/BUG-040.md`
- `docs/gotchas.md#reading-the-forge`
- `docs/gotchas.md#testing-an-adapter-or-a-fake-forge`
- `docs/gotchas.md#testing-a-session-or-the-runner`
- `docs/decisions/D-272.md`
