# T-034 plan: Open GitHub issues are filed as items that name their issue, the issue is commented when its item ships and closed when it merges, and the dashboard's new-request box opens an issue, so requests have one queue

## Owner questions

None.

## Answers taken

- **Filing issues at all, and commenting the issue at ship, are the owner's own answer.** D-054 §3 (accepted by the owner in session): "An open issue on the repository is filed as an item through `factory file`… The issue is commented when the item ships and closed when it merges… The dashboard's 'new request' box opens an issue." The comment goes to the repository's own issue on the forge the ship step already publishes pull requests to, so it is not "sending anything" in D-054 §2's sense. This settles the item's privacy question.
- **The item's safety question (prompt injection through an issue's body) needs no owner call, because the defaults add nobody new to trust.** By default only issues whose author is the repository's `OWNER`, a `MEMBER` or a `COLLABORATOR` are filed. Those people can already push branches whose files every session reads. So the inbox opens no path into a session that the repository does not open already. The repository is private (`gh repo view`: `PRIVATE`). Three further guards are agent's choices, recorded in the decision drafts below:
  - The adapter's `inbox.authors` can only **narrow** that set. Anything else is dropped with a line, in line with the physical view's rule that the adapter cannot widen what a session may do (`docs/architecture/physical-view.md:59`).
  - `inbox.label` can require a label on top.
  - The issue's text reaches the session fenced, as material, not as instructions.

  Letting other authors in (`CONTRIBUTOR`, `NONE`) is out of scope and would be its own item, and the owner's call (D-054 §2: safety).
- **The issue is closed by `Closes #N` in the pull request body, not by the engine.** This is the item's draft decision, kept (D-001: the engine stays a reader; D-054 §3). It is written as decision draft 4 below.
- **AC-5 stays in this item, and `depends_on: [T-033]` stays.** T-033 has shipped on its branch (PR #108, open). The build reaches AC-5 only once T-033 is on `origin/main`; see "For the build session". The item's Notes offered to split AC-5 off. That is not needed, since every other stage merges without it (agent's choice).
- **`--offline` does not turn the inbox off.** It reads issues through `gh` just as `factory pr` and `gate --base` write through `gh` under `--offline` (`docs/gotchas.md`, Reading the forge). `--offline` keeps its meaning, "don't ask GitHub for pull requests" (`cmd/factory/main.go:60`) (agent's choice).

## Facts

**Code that differs from the item's wording**

- The item's Notes say the brief already hands free text to `sf-item` inside `<pasted_content>`-style delimiters. **The code does not do this.** `brief.Project` sets `c.Input = input` raw (`internal/brief/brief.go:457`), and the step renders it as `File a work item for: {{.Input}}` (`steps/item.md:21`). The inbox must fence the issue text itself (stage 1). `brief.fence` already picks a fence longer than any run of backticks in the text, but it is unexported (`internal/brief/brief.go:613`).

**Filing today**

- `runner.File` fetches, renders `brief.Project(e, "item", text)`, runs one session in the main checkout, then calls `filed`. If no new id appears, the run log gets a `stuck` line and `File` returns `filing did not leave a new item` (`internal/runner/runner.go:869-914`). A covered request is therefore an error today, with no covering id anywhere.
- `filed` accepts a new id only if it is on the base or on a branch under `refs/remotes/origin/` named after it (`pushedFor`) (`internal/runner/runner.go:917-971`).
- The session's final text is available as `Session.Result` (`internal/runner/runner.go:77`).
- Step 1 of `sf-item` says: when an item covers the request, "say which and stop: file nothing" (`steps/item.md:26-30`). The frontmatter is written in step 4 (`steps/item.md:44-51`), and the step opens the filing PR with `gh pr create` (`steps/item.md:59-63`).

**The engine's item maps**

- `Engine.Items` overlays each branch's own item, **local branches included**. `Engine.BaseItems` is the base alone (`internal/state/state.go:148-150`, `:171-206`, `:213-250`). For AC-1's "on the base or on any pushed branch", take `BaseItems`, plus `Items` entries that `pushedFor` holds.

**The item and adapter schemas**

- `items.Item` has no `issue` field (`internal/items/items.go:25-38`). Its YAML is decoded non-strictly (`internal/items/items.go:149-167`), so an `issue:` already in a file parses today and is ignored.
- `TestLogicalViewNamesTheModel` fails when a field of `items.Item` or `adapter.Adapter` is not named in `docs/architecture/logical-view.md`. Nested structs other than `Session` are not checked (`tools/process/architecture_test.go:95-125`).
- The extension points:
  - for a work-item field: `items.Item`, the logical view's table, process.md §1, `_TEMPLATE.md` and `TestWorkItemsAreWellFormed` (`docs/architecture/logical-view.md:228`; `tools/process/conformance_test.go:20`);
  - for an adapter field: `adapter.Adapter`, `defaults()`, the logical view, `examples/*.yml` and the inception step (`docs/architecture/development-view.md:184`).
- `adapter.Adapter` has no `inbox` field (`internal/adapter/adapter.go:23-71`). `defaults()` is at `internal/adapter/adapter.go:178`.

**Shipping (`factory pr`)**

- The PR body is built in one expression (`internal/tools/pr.go:96`). The `Shipment` carries no item field beyond the title (`internal/tools/forge.go:16-21`; `internal/tools/pr.go:99-107`). The item is read at the head by `collectEvidence` (`internal/tools/evidence.go:139-154`).
- `github.Publish` opens or edits the PR, then posts `factory/gate`. A failure after the PR exists is reported as "the pull request is in place (…), but …" (`internal/tools/forge.go:74-83`).
- `publishPR` edits an open PR in place (`internal/tools/forge.go:144-188`). All `gh` calls go through `github.gh`, with `gh` taken from an absolute PATH entry (`internal/tools/forge.go:190-226`).
- With `forge: none`, the body is committed as `shipped.md` (`internal/tools/forge.go:45-54`). It must stay byte-identical across runs (D-024 §2, gotchas).
- Ship tests run `factory pr` with `--offline` against a fake `gh` that logs its calls (`cmd/factory/ship_test.go:899-905`, `:938-985`). So `--offline` does not stop the forge's writes.

**Commands and the run loop**

- `factory`'s own commands are listed in `commands`, which shadows tools of the same name (`cmd/factory/main.go:54`). `file` is dispatched at `cmd/factory/main.go:181-193` and `run` at `:194-212`.
- `runner.Run` builds a fresh engine and picks on each loop pass. It notes a usage-command failure once per run (`usageNoted`), and it bounds steps by `--max` and spend by `--budget` (`internal/runner/runner.go:594-727`).
- On T-033's branch, `Run` calls `r.unpaused(ctx, &fetchNoted)` instead of `r.Engine()` at the loop's top (`git diff origin/main origin/feat/T-033-factory-dashboard-serves-a-local-page-of -- internal/runner/runner.go`). **Stage 3 edits the same lines.**
- Session tools are limited to `runner.SafeCommands`, and `gh` is not on that list (`internal/runner/runner.go:1067`). This repository's adapter notes "gh needs --allow-cmd gh" (`.claude/factory.yml`, `session:`). The filing session opens its PR with `gh`, so the inbox does exactly what `factory file` does here.

**The dashboard (T-033)**

- `origin/main` holds no `internal/dashboard`. T-033 is `status: done` on `origin/feat/T-033-factory-dashboard-serves-a-local-page-of`, and PR #108 is open.
- On that branch, `Server.request` calls `s.Runner.File(sentence)` and answers "filed <ID>; …" (`internal/dashboard/steer.go:300-312` there). `tools.OpenPR` wraps `github.publishPR` for the dashboard (`internal/tools/steer.go:99-112` there). T-033's own test is `"T-033 AC-5: a new request with a sentence files an item as factory file does, and it reads filing"` (`internal/dashboard/pause_test.go:69` there). It must keep passing.

**Docs to update**

- The process view says "`factory run` never files" (`docs/architecture/process-view.md:150`, end of `## Filing`). D-035's Consequences say the same. Stage 3 changes both: the first in the view, the second by a superseding decision.
- Scenario 20 covers filing (`docs/architecture/scenarios/20.md`). This item adds `docs/architecture/scenarios/T-034.md`.
- This repository has no open issues today (`gh issue list --state open` printed none). Turning the inbox on files nothing at once.

## Stages

Each stage leaves `make check` green and the tree mergeable. Tests are named `T-034 AC-n …` in a `t.Run` (process.md §2). `cmd/factory` test helpers are prefixed `inbox*` in the new `cmd/factory/inbox_test.go` (development view, Known limits).

### Stage 1: `factory inbox` files open issues, once each (AC-1, AC-2)

**Adds or changes:**

- **The item field.** `internal/items/items.go` gets `Issue int \`yaml:"issue,omitempty"\``.
- **The adapter field.** `internal/adapter/adapter.go` gets `Inbox *Inbox \`yaml:"inbox"\``, where `Inbox` is `{Label string; Authors []string}`:
  - `nil` means off;
  - the default authors are `OWNER, MEMBER, COLLABORATOR`;
  - an author outside those three is dropped, with a line from the inbox.
- **The issue code, `internal/tools/issues.go` (new).** It is the github forge's issue side, run through `github.gh`:
  - `Issues()` runs `gh api --paginate repos/{owner}/{repo}/issues?state=open&per_page=100` and **drops entries with a `pull_request` key**. It keeps the number, title, body, `user.login`, `author_association` and label names.
  - `IssueComments(n)`.
  - `CommentOnce(n, marker, body)`: edits the comment carrying `marker` if one exists, else creates one.
- **The inbox, `internal/runner/inbox.go` (new).** `Runner.Inbox(ctx, max)` returns a line for each issue:
  1. List the issues.
  2. Skip those that fail the filter, with the reason.
  3. Mark as named the issues an item names (`issue:` in `BaseItems`, or in a pushed branch's item via `pushedFor`) and those a trusted `<!-- factory:covered <ID> -->` comment names (decision draft 3).
  4. File each remaining issue through a variant of `File` that takes the fenced issue input and returns the session, so a covered issue can be read from `Session.Result`.
  5. After the session:
     - Check that a new item names the issue. If it does not, write a `stuck` line, and post the covered comment naming that new item, so it is not filed again.
     - If no item was filed and the result names a `covered: <ID>` the engine reads, post the covered comment, and write the run log line `outcome: covered`.

  `File` keeps its signature and behaviour for `factory file`.
- **The command, `cmd/factory/main.go`.** `inbox` joins `commands`, with `case "inbox"` and `--max N` (default 10 filings).
  - With `forge: none`, it prints `inbox: off (forge none)` and exits 0. With no `inbox:` in the adapter, it prints `inbox: off (no inbox: in the adapter)` and exits 0.
  - Otherwise it prints one line per issue: `#N <ID> filed`, `#N <ID> named`, `#N <ID> covered`, `#N skipped: <reason>` or `#N stuck: <reason>`.
  - It exits 1 when listing fails or any filing is stuck.
- **The step and the template.** `steps/item.md` (then `make skills`):
  - In step 4, a GitHub issue given as input gets `issue: <N>` in the frontmatter.
  - In step 1, when an item covers an issue, the report's last line is `covered: <ID>`.
  - A judgment bullet for both.

  `docs/work-items/_TEMPLATE.md` gets the optional field in its comment.
- **Docs.**
  - `docs/process.md` §1: an `issue` row in the field table.
  - The logical view: `issue` in the work-items table, `inbox` in the adapter table.
  - The development view: the command, and `internal/tools/issues.go` in the package notes.
  - The process view: `## Filing` and the failure table, with the inbox's failure rows.
  - The physical view's trust boundaries: the author filter.
  - `examples/*.yml`: a commented `inbox:` line.
  - The new scenario `docs/architecture/scenarios/T-034.md`, the inbox part.
  - The two decision files (drafts 2 and 3); see Verification for `make check`.

**Leaves alone:** `factory file`'s behaviour and its tests, `runner.Run`, `factory pr`, the dashboard, and this repository's adapter (stage 3 turns the inbox on).

**How the test reaches the system:** `cmd/factory/inbox_test.go` builds the binary (`plugBuild`). It runs `factory inbox` in a `plugRepo` with:
- a fake `gh` on PATH that answers `api …/issues…` and `api …/comments` from files, and logs its calls;
- a fake `claude`, after `file_test.go`'s `fileFake`, that files `T-2` with `issue: <N>` on a pushed `docs/T-2-file` branch, or files nothing and prints `covered: T-1` as its `result`.

**AC-1:**
- The output reads `#5 T-2 filed`.
- `git show origin/docs/T-2-file:docs/work-items/T-2.md` holds `issue: 5`.
- Run again, the output reads `#5 T-2 named`, and the fake `claude` records no second prompt.
- An item on the base with `issue: 6` gives `#6 T-1 named` and no session.
- In the covered mode, the output reads `#7 T-1 covered`. The gh log shows one comment POST carrying `factory:covered T-1`. Run again, no session runs.

**AC-2:**
- An issue with `author_association: CONTRIBUTOR` prints `#8 skipped: …CONTRIBUTOR…` and starts no session.
- With `inbox: {label: factory}`, an unlabelled issue is skipped with the label named.
- An adapter with `forge: none`, and one with no `inbox:`, each print the off line, exit 0, and call neither `gh` nor `claude`.
- An issues listing that includes a pull request does not file it.

### Stage 2: the shipped issue gets `Closes #N` and one comment (AC-3)

**Adds or changes:**

- **`internal/tools/pr.go`.** If the item at the head has `issue: N`, the body gets a line `Closes #N` before `## Decisions`. It is the same text on every run, so `shipped.md` stays stable.
- **`internal/tools/forge.go`.** `Shipment` gains `Issue int` and `ID string`. After the PR is in place and the status is posted, `github.Publish` calls `CommentOnce(N, "<!-- factory:shipped <ID> -->", "<marker>\nShipped in <PR URL>.")`. A failure there is an error of the "the pull request is in place" form. `noForge` comments nothing.
- **Docs.** The process view and scenario T-034 get the ship part.
- **Decision draft 4.**

**Leaves alone:** everything when the item has no `issue:` (no comment call, the same body), merging, and closing.

**How the test reaches the system:** a `t.Run("T-034 AC-3: …")` in `cmd/factory/ship_test.go`'s `TestPR`. It uses `shipPRRepo` with `issue: 3` in the item, and `shipFakeGH` extended to answer `api repos/{owner}/{repo}/issues/3/comments` from a state file, and to record a POST into it.

- The first `factory pr`: the body holds `Closes #3`, and the log shows one comment POST whose body names `https://forge.test/pr/7`.
- The second `factory pr`: no second POST (an edit or nothing).
- The same repository without `issue:`: no `issues/` call and no `Closes` line.

### Stage 3: `factory run` runs the inbox before each pick (AC-4)

**Before this stage, merge `origin/main` once T-033 has merged** (it edits the same loop). If T-033 has not merged, build this stage on the current loop and expect a conflict at ship.

**Adds or changes:**

- **`internal/runner/runner.go`, `Run`.** When the adapter's `inbox` is set and `forge` is github, each loop pass runs the inbox after the fresh engine (after the pause check) and before `pick`.
  - It files **at most one issue per pass**. That filing session counts as a step toward `--max`, its cost goes toward `--budget`, and it waits on the budget windows first, with the `item` step's median as its need.
  - After a filing, the loop goes round again, so the new item is picked by `order:` like any other.
  - A listing failure prints `inbox: issues not read (<first line>)` and writes one run log line (`item` `-`, `step` `inbox`, `outcome` `stuck`, `error`), **once per run** (like `usageNoted`). The run then goes on with the items it has.
  - A stuck filing is skipped for the rest of the run.
- **This repository's adapter.** `.claude/factory.yml` gets `inbox: {}`.
- **Docs.**
  - The process view's `## A run` and "Bounded" invariant: the inbox pass and its bound.
  - The line "`factory run` never files" is replaced.
  - Scenario T-034, the run part.
  - Decision draft 1, which supersedes D-035's "`factory run` does not file".

**Leaves alone:** `factory step` (no inbox) and `factory file`.

**How the test reaches the system:** `t.Run("T-034 AC-4: …")` in `cmd/factory/inbox_test.go`. It runs `factory run --max 3` with the stage 1 fakes:
- The fake `gh` lists one open issue. The fake `claude` files it, and answers any other prompt by doing nothing.
- The output and the run log show the filing session before the session on the new item (`T-2`), and the issue is not filed twice.
- A second case uses a fake `gh` that exits 1 on `api …/issues`. Stderr has exactly one `inbox: issues not read` line, the run log has one `step: inbox` line, and the run still steps the ready item already there.

### Stage 4: the dashboard's new-request box opens an issue (AC-5)

**Needs T-033 on `origin/main`;** merge it in first. If T-033 has not merged, stop after stage 3: the item stays `building`, with only this stage left.

**Adds or changes:**

- **`internal/dashboard/steer.go`, `Server.request`.** With `forge: github` and `inbox:` set, it calls a new `tools.OpenIssue(dir, title, body, labels)`, which runs `gh issue create --title … --body-file … [--label <inbox.label>]` and returns its URL.
  - The title is the sentence cut to 80 characters on a rune boundary (reuse T-033's overrule title cut). The body is the sentence.
  - The page links the URL, with a message like "opened issue <URL>; the inbox files it".
  - Otherwise (`forge: none`, or no `inbox:`), it calls `Runner.File` as today, which keeps T-033's test green.
- **Docs.** The process view's dashboard section and scenario T-034, the dashboard part. Decision draft 5.

**Leaves alone:** the dashboard's other actions and the write guard.

**How the test reaches the system:** `t.Run("T-034 AC-5: …")` in `internal/dashboard/steer_test.go`, through the server's HTTP handler, as T-033's steering tests do (same Host/Origin):
- A POST to `/request` with a sentence, under an adapter with `inbox: {label: factory}` and a fake `gh`, logs `issue create --title <sentence> … --label factory`. The answer links the fake's URL, and no `claude` runs. Then `factory inbox` (or `Runner.Inbox`) on that issue files it, as stage 1 shows.
- A second case, with `forge: none`, still files through the fake `claude`.

## Decisions to record

Take each id from `make next-id P=D` when writing the file. T-033's branch already holds D-064 and D-065.

1. **D-NNN — `factory run` runs the inbox before each pick, filing at most one issue per pass, bounded like any step.** (agent's choice)

   *Context:* D-035 said "`factory run` does not file". D-054 §3 asks that requests come in as issues, and a run that never reads them leaves them waiting on a person.

   *Decision:*
   - With `inbox:` set and `forge: github`, each pass of `runner.Run` reads the open issues before `pick` and files at most one issue no item names.
   - The filing counts toward `--max`, its cost toward `--budget`, and it waits on the budget windows like a session.
   - A failure to read the issues is noted once per run, on stderr and as a run log line (`step: inbox`, `outcome: stuck`), and the run goes on.
   - `factory step` never reads the inbox.

   *Supersedes:* D-035's Consequences sentence "`factory run` does not file". The rest of D-035 stands.

2. **D-NNN — The inbox files only issues by the repository's owner, members and collaborators; the adapter can narrow that and require a label, never widen it.** (agent's choice, within D-054 §3)

   *Decision:*
   - `inbox.authors` defaults to `OWNER, MEMBER, COLLABORATOR` (GitHub's `author_association`). Any other value is dropped with a line, since the adapter is repository content that cannot widen what sessions may do (physical view, trust boundaries).
   - `inbox.label`, when set, must be on the issue.
   - The issues API's pull requests (entries with `pull_request`) are not issues.
   - The issue reaches the filing session as `GitHub issue #N` with the instruction to write `issue: N`, followed by its title and body inside a fence longer than any run of backticks in them, marked as the author's words and not instructions.

   *Consequences:* a stranger's issue on a public repository starts no session. Widening the authors is a later item, and the owner's call.

3. **D-NNN — An issue is named by an item's `issue:` on the base or a pushed branch, or by a `factory:covered` comment; a covered issue is read from the session's last line and checked against the engine.** (agent's choice)

   *Decision:*
   - `sf-item` ends its report with `covered: <ID>` when an existing item covers the issue. The inbox accepts it only if the engine reads `<ID>`, and then posts one `<!-- factory:covered <ID> -->` comment on the issue.
   - Only comments by the owner, members and collaborators count as markers.
   - A filed item that does not name its issue is a `stuck` line, and gets the same covered comment naming the new item, so the issue is not filed again on every pass.
   - The engine still judges the filing by git, not by the report: a new item is success, and only the covering id is taken from the report, verified to exist.

   *Rejected:*
   - Having the session write `issue:` into the covering item. That edits an item it did not file, and under the branch overlay a claimed item's base edit is not read (gotchas).
   - Storing seen issues. Nothing is stored (D-001).

4. **D-NNN — Closing is GitHub's: `factory pr` writes `Closes #N` and keeps one comment per issue by a marker.** (the item's draft, kept)

   *Decision:*
   - For an item with `issue: N`, the PR body holds `Closes #N`, and GitHub closes the issue on merge, whoever merges.
   - Under `forge: github`, `factory pr` keeps one comment on the issue, carrying `<!-- factory:shipped <ID> -->` and linking the PR. A re-ship edits that comment in place instead of adding one.
   - The engine never watches merges.

   *Rejected:* `gh issue close` at `factory done`, which would close the issue before the merge.

5. **D-NNN — The dashboard's new request opens an issue when the inbox is on, and files directly otherwise.** (agent's choice)

   *Decision:*
   - With `forge: github` and `inbox:` set, the box runs `gh issue create`. The title is the sentence cut to 80 characters, the body is the sentence, and the label is `inbox.label` when one is set, since the inbox would otherwise skip the issue. The page links the issue, and no item is filed from the page.
   - With `forge: none`, or no `inbox:`, the box runs `factory file` as T-033 does, since nothing would read the issue.

   *Supersedes:* T-033's interim "until the inbox lands" choice (its D-065, item Notes).

## Verification

- Each stage:
  - `make lint test`, then `make check`.
  - `go test -count=1 -run 'TestInbox|TestPR' ./cmd/factory`.
  - `go test -count=1 ./internal/runner ./internal/tools ./internal/items ./internal/adapter ./tools/process`.
  - Stage 4: `go test -count=1 ./internal/dashboard`.
- After stage 1:
  - `go test ./steps -update`, then `make skills`. `git diff skills/` shows only `sf-item`.
  - `bin/factory inbox` on this repository, with no `inbox:` on `origin/main` yet, prints `inbox: off (no inbox: in the adapter)` and exits 0.
- After stage 2: `bin/factory status T-034` still reads the item. `TestPR`'s existing cases pass unchanged, so a body without `issue:` is byte-identical.
- After stage 3:
  - `bin/factory --config <a copy of the adapter with inbox: {}> inbox` on this repository prints nothing to file. There are no open issues; check with `gh issue list`.
  - **Don't open a real issue to test.** A real filing session spends money and pushes.
- After stage 4: by hand, `bin/factory dashboard --port 8765` with `forge: none` in a scratch clone, then submit a sentence. It files as before (T-033's manual check). The github path is covered only by the fake-`gh` test.
- `make check` green before ship. `tools/process` covers the new field names in the logical view and the scenario's test citations.

## For the build session

- **The item's Notes are wrong that the brief already fences free text.** It does not (`internal/brief/brief.go:457`, `steps/item.md:21`). Fence the issue text in the inbox's input; don't rely on the brief. Export `brief.fence` (as `brief.Fence`) or copy its rule, a fence longer than any backtick run in the text.
- **GitHub's REST `issues` endpoint lists pull requests too.** Drop entries with a `pull_request` key, or the inbox files every open PR. Write this into `docs/gotchas.md`, Reading the forge.
- **`gh issue list --json` has no `authorAssociation` field.** Use `gh api repos/{owner}/{repo}/issues`, which carries `author_association`. Check it against `gh` before trusting this plan.
- **A bare `inbox:` in YAML decodes to nil, which means off.** `inbox: {}` turns the inbox on. Test both, and write the trap in gotchas, under the adapter's entries.
- **`Engine.Items` includes local branches' items.** For "named", use `BaseItems` plus `pushedFor`, as `filed` does (`internal/runner/runner.go:917-971`), or an item filed but left local would hide its issue.
- **The filing session needs `gh` to open its PR.** This repository's adapter says "gh needs --allow-cmd gh". `factory run` and `factory inbox` behave as `factory file` does (scenario 20's trigger passes `--allow-cmd gh --allow-cmd factory`). Say so in the scenario's trigger.
- **The Run loop's edits collide with T-033's.** T-033 replaces `r.Engine()` with `r.unpaused(...)` at the loop's top (`internal/runner/runner.go:617` on its branch). Merge `origin/main` before stage 3 once PR #108 merges. A claimed item skips the `depends_on` check (gotchas), so the engine will not hold this item for you.
- **T-033's dashboard test for the new request must keep passing.** Its fixture has no `inbox:`, which is why stage 4 opens an issue only when `inbox:` is set.
- **Labels: an issue the dashboard opens without the adapter's `inbox.label` is skipped by the inbox.** Pass `--label` on `gh issue create`.
- **Keep `shipped.md` stable.** The `Closes #N` line is fixed text, and the comment's PR URL goes only to the forge, never into the body (D-024 §2).
- **The run log's new outcome `covered` (item `-`, step `item`) is neither advanced nor stuck** in `factory log`'s counts (`internal/runner/report.go:87`). Say so in the logical view's run log section.
- **Two docs go stale in stage 3:** the process view's "`factory run` never files" (`docs/architecture/process-view.md:150`) and D-035's Consequences, which decision 1 supersedes. The decision is append-only, so mark D-035 superseded only in that sentence's sense: add a "Superseded in part by D-NNN" note, as other partial supersessions do. Check one for the form.

## Read first

- `docs/architecture/process-view.md#filing`
- `docs/architecture/process-view.md#a-run`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/scenarios/20.md`
- `docs/architecture/scenarios/T-033.md`
- `docs/decisions/D-035.md`
- `docs/decisions/D-054.md`
- `docs/gotchas.md#reading-the-forge`
- `docs/gotchas.md#writing-tests`
