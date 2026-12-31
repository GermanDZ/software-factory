# T-150 plan: A change agreed in an item's discussion is applied, recorded as the owner's and merged, wherever the item stands

Three stages, one build. Stage 1 applies a change on an item no branch claims, with its pull request, merge and hold, and the refusal of AC-5. Stage 2 is the claimed item. Stage 3 is the done item and the decision. The spec judge's three findings (observed, `judgments/spec.md`) all hold against the code; they are calls 5, 6 and 7 below, and where one narrows AC-2's wording, the plan's reading is the one to test.

## Owner questions

None.

## Answers taken

Made already:

- What applied means in each place, that agreement in the thread is the approval, that `merge: self` merges it, and that an applied change touches only the items and decisions directories (D-272 §3, §4, §6, accepted by the owner).
- The session holds no credentials; the runner's tools post, push and merge (D-272 §7, D-096).
- The session works in `<worktrees>/<ID>-discuss`, detached where the id is read, and a reply is posted once per comment read (D-276 §1, §3).
- An open question or proposal holds its item in `factory run` only (D-277 §3).
- An edit to a claimed item goes on its branch (D-065 §3's reason, D-272 §4).

Made in this plan, each recorded by a draft below (agent's choice):

1. **The session edits files in its worktree; the tool commits them.** It reads what differs, checks it, and commits on the ref the id is read from now. The session commits nothing and gets no new credentials.
2. **The decision's file is the tool's.** The session gives the text in the reply's `decision`. One function writes it, shared with `tools.Overrule` (D-178 §1).
3. **Every change that goes to the base uses one branch name**, `docs/discuss-<ID>-<comment>`. It never claims the item, a rerun finds it, and the merge and the hold look for it.
4. **A refused change is posted as `factory: question`** (AC-5). An `answer` would settle the thread and let the item go on without what the owner agreed.
5. **"Reads next `sf-plan`" means "reads `claimed` with no plan in force"** (spec finding 1). Where the spec judge runs, here included, the next step is first `sf-judge-spec`, then `sf-plan`. The item changed, so its judge runs again as after any edit. A test of AC-2 uses `judges: []` for `sf-plan`.
6. **What sends built work back is a record the engine reads, not the criterion's number** (spec finding 2). A new number alone reads `shipped` while a pull request is open.
7. **Any agreed change to the criteria or the text of an item with work goes back to the build** (spec finding 3). A change to other frontmatter (priority, milestone, `depends_on`, parking) does not.
8. **A criterion a test names keeps its text under its number**; a changed one takes a number no test names. One nothing names may be reworded in place.
9. **An item whose agreed change is not merged yet is held.** Claimed before that, its branch would carry the old text and the change would never be read.
10. **`factory merge` merges nothing while the thread owes a reply or waits on the owner.** This closes the gap the item's last note asks about.

Invariants kept, from the views: a state is derived from files, never set; the engine runs no repository command; one session per item at a time in its own worktree; every wait has an end; a command that commits or pushes builds a new engine before it reads again. Extension points: a record on the item's branch with a case in `Engine.of` (logical view), and a tool in a step's `after:` (process view). No new state, step or adapter field.

## Facts

The code matches the item, but its line numbers have moved.

- `applied` is refused in `checkReply` (`internal/tools/discuss.go:109`). It is already read as a reply form, and settles the thread (`replyFormRe` and `discussionOf`, `internal/state/discussions.go`). A refused reply is removed (`discuss.go:84`); one the forge did not take is kept and posted by the next step with no session (`runner.postKept`, `internal/runner/discuss.go`).
- `sf-discuss` accepts `asked` and `settled` as its end (`steps/discuss.md`), so both `applied` and the question of call 4 count as advanced.
- `Engine.of` falls back to the base's plan when the branch has none (`internal/state/state.go:1335`); `reportCurrent` (`:1490`) and `brief.BuildOn` (`internal/brief/brief.go:192`) each repeat that fallback. `planned` (`state.go:1403`) never compares plan and item.
- The cases in `Engine.of` run in this order: `stop` (`state.go:1355`), `open && !work` (`:1364`), `open`, built, `work` (`:1380`), `plan`, else `spec`. `openPR` (`:1694`) returns `reviewed`, so `shipped`, when a criterion is unnamed.
- `spec` (`state.go:1885`) reads a verdict whose sha is not the item's blob as stale, next `sf-judge-spec`, before it looks at `observe`.
- `OwnWorkUnchangedSince` (`state.go:1977`) ignores `items_dir`. Deleting `judgments/tests.md` is the documented way to have work judged again (`docs/gotchas.md`, Verdicts), and `rounds` skips a deleted version (`internal/state/rounds.go`).
- `hasWork` (`state.go:2355`) sets aside decisions a branch adds, not ones it edits, and leaves out the tests `acceptance.md` names. Deleting that record would turn those tests into work.
- `acceptanceRoute` (`internal/state/acceptance.go`) goes to `sf-acceptance` only when the branch and the base hold no record.
- `BranchDecision.Owed` is false for an `accepted` decision with no verdict (`internal/state/branchdecisions.go`), so an owner's decision on an item's branch starts no judge.
- A branch claims an item when the id is a whole segment, `(^|/)<ID>(-|$)` (`state.claim`, `state.go:710`). `docs/discuss-T-10-57` does not match.
- `CommitOnRef`, `PushSHA`, `OpenPR` and `NextID` exist (`internal/tools/steer.go`). `CommitOnRef` commits on a ref's tip with no worktree; `OpenPR` returns the URL whether it creates or finds the pull request.
- `Overrule` (`internal/tools/overrule.go`) composes the text, commits, pushes and opens the pull request in one function, and names the owner from `git config user.name`.
- `mergeTool` (`internal/tools/merge.go`) fetches, builds a fresh engine and copies only `LookupThreads` to it (`:74`). Its decision path (`:151`) checks every changed path from git and from the forge, and every check; with none reported it merges, as `steps/merge.md` says. This repository's CI does not run on pull requests (`.github/workflows/check.yml`).
- A sub-engine (`item_base`) also copies only `LookupThreads` (`internal/state/itembase.go:99`).
- `runner.step` refuses an item a live run holds before anything else, again before the worktree is made and again before the session. Its own start line then holds the item for every other run of the clone (`internal/runner/start.go`, `Held`). The tools run before the ending line is written.
- `Worktree` reuses an item's worktree as it finds it (`internal/tools/worktree.go`). A commit pushed from elsewhere leaves that checkout behind its branch.
- `pick` holds by id through `hold` and `passed` (`internal/runner/runner.go:1491`). Each pass of `Run` sweeps (`:973`), then picks a reply (`:1006`).
- `ship` sets `status: done` on the branch before the merge, and `merge` refuses an item whose pushed branch does not say `done` (`pushedDone`).
- `TestAcceptanceT149Reply` has a case that posts `factory: applied` with no edit and wants a refusal (`cmd/factory/sessiontest/discuss_acceptance_test.go:662`). It still holds: no edit is refused.

## Stages

### What the session leaves, in every stage

`<items_dir>/<ID>/discuss.json` gains one optional field:

```json
{"issue": 57, "read": 1234, "body": "factory: applied\n\nWhat changed.", "decision": "The call in one line.\n\nIts reasons."}
```

With `factory: applied`, the worktree's other differences are the change. With any other form they are ignored, as today.

| Where the id stands | The session edits | `decision` |
|---|---|---|
| Item not done, claimed or not | the item's own file, in place | when the discussion settles a call |
| Item done | writes `<items_dir>/<ID>/new-item.md`, an item file with `id: NEW` and `# NEW: <title>` | same |
| Decision | nothing | required |

**What differs** is every path that is not the same in the worktree as at the commit it started from, tracked or not, a commit the session made included, less ignored files and `discuss.json`. The start is the merge-base of the worktree's `HEAD` and the ref the id is read from. Bodies are read only from regular files with no symlink below the worktree (`noSymlinkBelow`).

The tool then takes the first that applies:

1. **A path outside `items_dir` and the decisions directory, or one that is not a regular file:** nothing is committed. It posts a reply whose first line is `factory: question`, then `The agreed change was not applied:` with the reason and at most ten paths, that nothing was pushed, and what to answer to try again. The step advances to `asked`, so the item stays held.
2. **Any other path the table does not allow** (a verdict, `gate.md`, another item, a decision file), no change at all, an item that does not parse, a changed `id` or `issue`, a `status` changed to anything but `parked`, or from `parked` to `pending`, a missing or unwanted `decision`, or a reused criterion number (call 8): the reply is refused and removed, and the session is told, as for any refused reply.
3. **The item's file changed since the session started:** when only `status:` differs, the tool keeps the ref's status. Any other difference is reported as in 1.
4. **Applied**, as the stage says.

Every commit carries the trailer `Factory-Discussion: <ID> #<issue> to <comment>`. When the target already holds that trailer, or the branch of call 3 exists, the tool commits nothing and goes on to the pull request and the comment. A push or a forge call that fails keeps `discuss.json`, so the next step finishes it with no session.

The posted comment is the session's body, then the tool's own line with the link, then the marker. The link is the pull request's URL, or `<repository URL>/commit/<sha>` for a commit on a branch (the issue's URL without `/issues/<n>`).

### Stage 1: an item no branch claims, the refusal, the merge and the hold

Proves AC-1 and AC-5. Mergeable alone: `discussions` is off by default, and a claimed item, a done one or a decision gets the question of rule 1, saying the factory does not apply changes there yet.

- `internal/tools/discuss.go` keeps the reply; new `internal/tools/apply.go` holds the reading above and the commit. The tool fetches and builds a fresh engine first, as `merge` does, and reads the place from that.
- Commit on the item's base (`Engine.For`; the default base when the group's branch lacks the file), push to `docs/discuss-<ID>-<comment>`, open the pull request with `OpenPR`. When the criteria or the body changed and the base holds a plan, the same commit deletes `plan.md`.
- When an earlier `docs/discuss-<ID>-*` is still pending, nothing is applied: the question of rule 1 names its pull request, to be merged or closed first.
- New `internal/state/agreed.go`: `Engine.AgreedPending(id)` is the unmerged `docs/discuss-<ID>-<n>` branch, if any. A closed or merged pull request releases it; a failed lookup does not. `Engine.of` adds a note naming it.
- `mergeTool`: an id with a pending branch merges that one, through the decision path's checks with both directories allowed. Otherwise it does what it does today. In both cases it merges nothing while the id's discussion reads `reply-owed` or `asked`, or could not be read and the item names an issue. Offline and with discussions off, nothing changes. `LookupDiscussions` is copied to the fresh engine and to the sub-engine.
- `runner.Run`: after the sweep on each pass, try the merge of every pending branch under `merge: self`; no session, no step counted. `pick` and `stillOwed` pass over an id with a pending branch, and say so once: `<ID> waits: its agreed change is in <pull request>`. When nothing else is left and one waits on a running check or on `UNKNOWN` mergeability, wait 30 s and try again, at most ten times a run, through `r.wait`. A red check or a conflict is not waited for.
- `claim` refuses an id with a pending branch and names the pull request (call 9).
- `steps/discuss.md` and `internal/brief/discussion.go`: the `applied` form, when to use it (plain agreement, or a clear instruction with nothing left to ask), the table's row for where this id stands, the numbering rule, and `DiscussionLabel` reworded, since it now says the step writes one reply and nothing else. Then `go test ./steps -update`.

**Tests.** The built binary, a bare origin, and T-149's fake `gh` and `claude` (`discuss_acceptance_test.go`). The fake session gains files to write; the fake `gh` gains `pr create`, `pr list`, `pr view` and `pr merge`, the last really merging in the bare origin.

- AC-1: `factory step T-1 --step discuss` leaves one pull request whose diff is that item's file, and one `factory: applied` comment holding its URL. `factory run` then merges it under `self` when the checks are green, not when one is red, and never under `owner`; the item is not claimed before the merge. Agreement after a proposal, and a first clear instruction, both reach it. A second step posts and opens nothing.
- AC-5: a worktree with the item edited and one other path (a tracked file, an untracked one, one the session committed, a symlink) leaves the origin's refs as they were and one comment saying `not applied` with the path.
- Unit: a failed comment after the push, then a rerun: one commit, one pull request, one comment.

### Stage 2: a claimed item

Proves AC-2.

- **The commit** goes on the tip `Engine.Ref` names, pushed without force to the item's branch. It holds the item, any decision file and:

  | On the branch | Criteria or body changed, or a `decision` given |
  |---|---|
  | No work | `plan.md` is deleted. When the base holds a plan too, `agreed.md` is written with `plan:`, that plan's blob |
  | Work | `agreed.md` is written with `build: owed`; `judgments/tests.md` and `judgments/merge.md` are deleted; the plan stays |

  A branch whose item says `done` goes back to `in-progress`, which also keeps `merge` off it.
- **The record**, `<items_dir>/<ID>/agreed.md`: frontmatter `issue`, `comment`, and `plan` or `build`; the body is the session's words and the thread's link. One that does not parse counts as none, with a note.
- **The engine** (`internal/state/agreed.go`): `Engine.PlanRef(ref, id)` is where the plan in force is read, `""` for none, and a base plan whose blob the record names is none. `of`, `reportCurrent` and `brief.BuildOn` all use it. In `of`, after `stop` and before `open`, work with `build: owed` reads `building`, with a note naming the record, whether a pull request is open or not.
- **The build** deletes `agreed.md` in the commit that finishes the change (`steps/build.md`), as it deletes a refuted verdict. Until then the item reads `building` and the session is resumed. It may also delete an acceptance test of a criterion the change removed; that stays reported.
- **No session running:** `runner.step`'s hold covers the step. For `factory discuss` typed by hand, `tools.Env` gains `Busy func(id string) error`, set by the runner and the command from the run log, and asked just before the commit.
- **The item's worktree:** before the commit, uncommitted changes there to a path the commit touches, or a local branch that has diverged from the origin's, are reported as in rule 1. After the push, the worktree is fast-forwarded (`merge --ff-only`); with no worktree, the local branch is moved if one exists and nothing has it checked out. No other checkout is touched.

**Tests**, same fixture, `judges: []` unless said:

- AC-2, no work: a claimed item with a plan reads `claimed`, next `sf-plan`, and the edit is the pushed branch's last commit. With the plan on the base only, the same. With the spec judge on, next `sf-judge-spec`.
- AC-2, work: with the tests judge on and a current pass, a changed criterion reads `building`, next `sf-build`, with no pull request and with one open that names the head. So does a change to the body alone. After a build commit that deletes `agreed.md` it reads `built`, next `sf-judge-tests`.
- AC-2, no session running: with a live pid's start line for the item in the run log, the step and the bare tool commit nothing. A priority change alone leaves the state as it was.
- Unit: `PlanRef`; the numbering rule; the fast-forward and its refusals.

### Stage 3: a done item and a decision

Proves AC-3 and AC-4.

- **Done:** the tool takes the next id of the same prefix (`NextID`), puts it for every whole-word `NEW` in the frontmatter's `id` and the heading, sets `status: pending` and `issue: <n>`, and names the file as the adapter's `item_file` says. The text must name the discussed item, or the reply is refused. It goes to `docs/discuss-<ID>-<comment>`, so stage 1's merge and hold carry it. The done item's file is not in the commit.
- **A decision:** split `Overrule` into the edits (new `OwnerDecision`) and the publishing; its own output does not change by a byte. For a discussion, `Accepted by` is `<login> (owner), <date>, on issue #<n>: <comment URL>`, with the author, date and link of the newest comment read. Discussing a decision supersedes it, on the branch of call 3. Discussing an item supersedes nothing, and the file goes in the item's own commit, wherever stage 1, 2 or 3 puts it.
- With `decisions` unset or one file, `decision` is refused, and the brief says to write the call in the item's Notes.

**Tests:**

- AC-3: on a done item, a pull request adds one item with a new id that names the old one; the done item's blob is the same before and after the merge, and the new item then reads `ready`.
- AC-4: on a decision, the pull request adds an `accepted` decision with the login, the date and the comment's link, and sets the old one `superseded`; `factory status` then has no row for either. On an unclaimed and on a claimed item with `decision`, the new file is in the same commit, and no owner judge is owed.
- `TestOverrule` and the dashboard's tests pass unchanged.

**Left alone in every stage:** the dashboard's steering pull requests (the owner's), `open-pr`, `push`, D-277's hold, the bridge, and removing merged `docs/discuss-*` branches.

## Decisions to record

Take the ids with `make next-id P=D` at the build (D-280 was free on 2026-12-31). Each is `proposed`, origin T-150's plan under D-272.

**Draft A: A discussion's session edits its own worktree, and `factory discuss` commits what it may** (agent's choice)

1. With `factory: applied`, the tool reads what the session's worktree changed and commits it on the ref the id is read from. The session commits nothing.
2. It takes the item's own file, a new item for a done one, and the text of a decision, which the tool writes through the function `factory overrule` uses. Anything else in the two directories is refused back to the session, so it can write no verdict or gate record.
3. A path outside them stops the change: nothing is pushed, and the reply is a `factory: question` saying so, which keeps the item held.
4. A change to the base goes on `docs/discuss-<ID>-<comment>`. The commit names the comment, so a rerun applies nothing twice.
5. A decision made this way is `accepted` by the comment's author as owner: whoever D-272 §2 reads speaks for the owner here.

Rejected: a diff in the reply's JSON (hard to write, hard to check); letting the session commit on the item's branch (it would hold the item's worktree). Supersedes D-276 in part: §3's refusal of `applied`, and its consequence that the session's edits are always thrown away.

**Draft B: An agreed change voids the plan or the verdict it outdates, through a record the build answers** (agent's choice)

1. A change to an item's criteria or text, or a call settled on it, voids its plan when nothing is built, and is owed a build when something is. Other frontmatter voids nothing.
2. `agreed.md` on the branch says which. `build: owed` reads `building` until the build deletes the file, with a pull request open or not. `plan: <blob>` is a base's plan that no longer counts.
3. The tests and merge verdicts are deleted in the same commit, so nothing ships on them.
4. T-150 AC-2's "next `sf-plan`" is the step after the spec judge where one runs.
5. A criterion a test names is not reworded under its number.
6. Acceptance tests already written stay. The build adds tests for the new criteria and may delete those of a removed one.

Rejected: the new number alone (reads `shipped` with a pull request open); comparing the plan with the item on every read (a done commit or a priority would void it); deleting the acceptance tests (outside the two directories).

**Draft C: The factory merges a discussion's pull request, and holds the item until it is merged** (agent's choice)

1. Under `merge: self`, `factory run` tries each pass to merge pending `docs/discuss-*` pull requests: open, no draft, mergeable, only the two directories, no check red or running; none reported is green, as for a judged decision. By hand it is `factory merge <ID>`.
2. Until then `factory run` starts nothing on the id and `factory claim` refuses it. Closing the pull request drops the change and releases it.
3. `factory merge` merges no pull request of an id whose discussion owes a reply or waits on the owner.
4. With nothing else to do, the run waits for a running check, ten times 30 s at most.

Consequence: under `merge: owner` the item waits for the owner's merge. Supersedes D-065 in part, as D-272 announced.

## Verification

- Each stage: `make test-fast FAST_PKGS="./cmd/factory/sessiontest ./cmd/factory/mergetest ./cmd/factory/claimtest ./cmd/factory/statustest"` for the command tests it reaches, then `make lint test-fast`.
- Stage 1 also: `go test ./steps ./internal/brief ./internal/runner`. Stage 2: `go test ./internal/state`. Stage 3: the overrule tests in `claimtest` and `go test ./internal/dashboard`.
- Before the push: `make check`.
- By hand, in a fixture: `factory brief T-1 --step discuss` for an unclaimed, a claimed and a done item and a decision; each names the file to edit and no other.
- Not checked by any test: that a real session reads agreement rightly, and GitHub's own timing of `mergeable`. Put both under `## Not checked`.

## For the build session

- **Read before coding:** the `gotchas.md` sections "Verdicts, build stops and rounds", "Pull requests, reviews and outcomes", "Decisions, steering and the dashboard", "Running sessions" and "Git calls in the engine and the tools". No brief carries them.
- **Traps**, for `gotchas.md`, "Decisions, steering and the dashboard":
  - An `Engine` built inside a tool, and a sub-engine, has no `LookupDiscussions` unless it is copied: `Discussions` then answers offline, and a guard built on it passes silently.
  - Deleting a branch's `plan.md` changes nothing while the base holds one. Every reader goes through `PlanRef`.
  - Deleting `acceptance.md` makes its tests count as work.
  - After a commit made with plumbing on an item's branch, its worktree is behind; a session there would diverge from the origin.
- The merge-base start (rule "what differs") also covers a branch that moved or was rewritten: more paths then differ, and the change is refused rather than guessed.
- `discuss` must take the place from the engine it builds after its fetch, not from the brief: the item may have been claimed, shipped or merged while the session ran.
- A merge that lands between that fetch and the push leaves a commit past the merged head. `releases` keeps the branch claiming, and the item reads `building`: right, since the change is not built.
- After an applied reply that moved `Engine.Tip(id)`, drop the id from `Run`'s `skip`, or a ship left held keeps the item out for the rest of the run.
- The tool's own question is not `ownComment`: `ReplyForm` recognises it. It needs the reply marker.
- `Fence` stays longer than any backticks in the thread; the new text of the brief goes outside it.
- A test's fake `claude` must write its edits before `discuss.json`, and executables with `testbin.WriteFile`.
- **Docs in the same commits:**
  - `docs/process.md` §4 ("Nothing applies an agreed change yet (T-150)") and §6 (a decision made in a discussion);
  - the logical view: the records table (`agreed.md`), `building`'s rule, and the changed plan rule;
  - the process view: the run's pass, and the bounded wait;
  - the development view: the `factory discuss`, `merge` and `claim` rows;
  - `docs/design.md`'s graph, if it states when `building` is read;
  - scenario T-149 (guarantee "The item's worktree and branch are not touched", and its path steps 4 and 6), and a new `docs/architecture/scenarios/T-150.md`;
  - `D-276` and `D-065`: only the line that marks them superseded in part.
- The views' sections have a 12,000-byte limit: detail goes in doc comments.
- `docs/vision.md` needs no change.

## Read first

- `docs/decisions/D-272.md`
- `docs/decisions/D-275.md`
- `docs/decisions/D-276.md`
- `docs/decisions/D-277.md`
- `docs/architecture/scenarios/T-149.md`
- `docs/architecture/logical-view.md#records-on-the-items-branch`
- `docs/architecture/process-view.md#invariants-a-change-must-not-break`
- `docs/gotchas.md#decisions-steering-and-the-dashboard`
- `docs/gotchas.md#reading-the-forge`
