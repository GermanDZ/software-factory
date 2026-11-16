# T-035 plan: Under merge self the factory merges a green pull request whose proposed decisions the owner judge has judged, one at a time, and the next shipped item re-ships on top of it

## Owner questions

None.

## Answers taken

- **Merging becomes the factory's on this repository**: D-054 §6 (accepted), which supersedes D-004 §3's `merge: owner` from that point on. AC-9's switch carries it out.
- **The item's owner question (wait for N merged-as-opened pull requests before switching?)**: not asked again. D-054 §6 ties the switch to the owner judge, and the owner can still overrule any merge by reverting it and superseding the decision (D-054 §4). The answer is no, and it is the item's own recommendation. Changing the vision's measure is not an owner case either: D-054 §2 leaves only the irreversible and outside-the-repository cases with a person, and D-054's Consequences already rewrite the M1 line.
- **The engine adds no check** (D-001, D-005): the merge runs in a session (the ship step, and a new merge step for decision pull requests), and the engine only routes. It reads no draft flag and no commit status: AC-1 and AC-4 both route to `sf-ship`, so the engine does not need to tell them apart. The session reads `isDraft` and `factory/gate`.
- **A verdict is a file the engine reads** (D-005 §2, D-055 §1): a branch decision's verdict is `docs/decisions/judgments/D-NNN.md` on the item's branch, read with the existing `Engine.DecisionVerdict` (`internal/state/decisions.go:131`).
- **The operator, not the repository, widens permissions** (D-010, physical view invariant): `gh pr merge` runs only when the operator passes `--allow-cmd gh`. The adapter can name the narrow rule, but cannot grant it alone.
- **The decisions this plan drafts** are under `## Decisions to record`, each marked "(agent's choice)". They take the item's Notes drafts and add what the code showed.

## Facts

- `nextStep` sends `Shipped` and `Filing` to `"merge"` and `Judged` to `"merge"`, a person's edge (`internal/state/state.go:59-60`, `:68`). `Engine.next` overrides only the plan skip, `Built` with no tests judge and `NeedsOwner` with the owner judge (`internal/state/state.go:1072-1085`). This is where AC-1 and AC-4 change.
- An open pull request with work reads `openPR`, then `conflicted` only when it would read `Shipped`, and `GateBehind` is set for every open one (`internal/state/state.go:499-505`). `conflicted` already sends a branch that no longer merges to `sf-ship` (`:1029-1050`, T-024).
- A merged or closed pull request clears `ref`, so the branch no longer claims the item, and `status: done` with no open PR reads `Done` (`internal/state/state.go:423-460`). AC-3 already holds for a ship that ran `factory done`. Its stage adds the test and keeps it true under `merge: self`. A merged *stage* (no `factory done`) reads `planned` from the base's plan.
- `GitHubPR` asks `gh pr list ... --json number,state,url,body` (`internal/state/state.go:1348-1366`). `State.PR` carries no draft flag and no status, and the engine does not need one (Answers taken).
- `Engine.Of` reads only base decisions as rows (`internal/state/state.go:387-389`, `loadDecisions` at `internal/state/decisions.go:53`, from `ls-tree` at the base). A decision a branch adds is invisible to the engine today. `decisionOf` checks a verdict's currency against the **base's** blob (`internal/state/decisions.go:196`). A decision that exists only on a branch has no base blob, so the branch check needs a rule of its own.
- For a base decision the verdict pins the blob **before** the judge's edit, and the judge edits on its own branch (`steps/judge-owner.md:44-46`). For an item the owner verdict pins the subject **after** the last edit (`steps/judge-owner.md:105-108`, `Engine.owner` at `internal/state/state.go:1374`). On an item's branch the judge edits the very blob it judges, so a pre-edit pin would be stale the moment it accepts.
- Any commit outside `items_dir` makes a tests verdict stale (`OwnWorkUnchangedSince`, `internal/state/state.go:926`, D-041). `docs/decisions/` is outside `items_dir`, so an owner verdict committed on an item's branch after the tests judge sends the item back to the judge.
- `decisionRows` lists `Proposed`, `Judged` and `NeedsPerson` (`internal/state/decisions.go:225-247`). `NextReady` returns only a `Proposed` row, then a `Ready` item (`internal/state/state.go:1114-1138`). `factory next` prints `NextReady` (`cmd/factory/main.go:301-313`).
- `runner.pick` takes the first row with a branch whose next starts `sf-`, then a ready item or a proposed decision (`internal/runner/runner.go:773-790`). A `Judged` row (next `merge`) is never picked.
- `runner.Run` is sequential: one `r.Step` at a time (`internal/runner/runner.go:599-731`). Each pick reads a fresh engine after `git fetch -q origin` (`r.unpaused`, `internal/runner/pace.go:58-65`). So "no second session while one runs" and "re-reads the base before picking" hold already. AC-7 needs a test, not a mechanism.
- `runner.Step` counts a session `advanced` only when the state is in the step's `to` and its own skill is no longer next (`internal/runner/runner.go:420`). Otherwise it resumes up to `retries`, then reads `stuck` (`:438-450`). `Run` skips an item only when it did not advance (`:729`). Under `merge: self`, a ship that leaves a red draft reads `shipped → sf-ship`: today that would resume three times and then read stuck.
- `brief.Build` refuses an id whose next does not start `sf-` ("it waits on merge, not on a session", `internal/brief/brief.go:64-75`). A decision's brief ends after the decision part (`:190-197`).
- `mergeRule` has four sentences. Under `self` with a forge it says only "once the gate is green, merge it" (`internal/brief/brief.go:533-543`), and it is rendered as `{{merge}}` in ship's step 7 (`steps/ship.md:78`, `:89`). `ship.md` starts from `[built, verified, conflicted]` and ends at `[shipped, done, commented]`, back `[built]` (`steps/ship.md:8-10`).
- `judge-owner.md` starts from `[proposed, needs-owner]` and ends at `[judged, needs-person, planned, claimed, ready]` (`steps/judge-owner.md:9-10`). Its decision mode creates the branch with `git switch -c` (`:42-43`) and says the merge is the owner's under `merge: owner` (`:79-81`).
- `checkSession` keeps an adapter rule only when it matches `toolRe`, `^Bash\(([A-Za-z0-9._-]+)(:\*)?\)$`, a single word, and that word is on `SafeCommands` or the operator's `--allow-cmd` (`internal/runner/runner.go:1067`, `:1074`, `:1079-1097`). `gh` is not on the list. The rules are passed as `--allowedTools`, and nothing is ever passed as `--disallowedTools` (`:985-1001`). `claude --help` lists `--disallowedTools`.
- The adapter's `Merge` defaults to `owner` (`internal/adapter/adapter.go:49-50`, `:194-195`). This repository's adapter reads `merge: owner` (`.claude/factory.yml:43`) and `allowed_tools: ["Bash(make:*)", "Bash(go:*)", "Bash(git:*)", "Bash(gofmt:*)"]` (`:59`).
- Many runner tests use `Merge: "self"` with `Forge: "none"` (`internal/runner/runner_test.go:70`, `:154`, `:208`, `:408`, `:458`, `models_test.go:48`, `start_test.go:56`, `around_test.go:72`, `file_test.go:55`, `paused_test.go:35`). Any rule keyed on `merge: self` that also fires with `forge: none` changes those tests.
- The docs AC-9 names: `CLAUDE.md:24` ("The owner merges"); `docs/vision.md:13` ("To keep the merge decision."), `:52` (the owner-time measure), `:65` ("no stop for the owner except the merge"); `docs/process.md:47` and `:71` ("Merge | the owner"); `docs/architecture/physical-view.md:63` ("The owner merges.").
- Status prints `gate ran <n> commit(s) behind <base>` from `State.GateBehind` (`cmd/factory/main.go:678-683`). The brief does not show it (`internal/brief/brief.go:118-140` prints only notes).

## Stages

Every stage keeps `merge: owner` exactly as it is (AC-8's state part is tested from stage 1 on). Each stage names the invariant it keeps and the extension point it uses, from the views' "For the next milestones".

### Stage 1: a shipped pull request under `merge: self` goes back to ship, and a merged one reads done (AC-3, AC-4)

- **Change**: `Engine.next` (`internal/state/state.go:1072`): `n == Shipped && e.Adapter.Merge == "self" && e.Adapter.Forge != "none"` → `sf-ship`. `NextReady` (`:1114`): under `merge: self`, after a proposed decision and before a ready item, return the first item in the adapter's order whose state is `Shipped` and whose next starts `sf-` (the merge queue; see the draft decision, §4). `steps/ship.md`: `from` gains `shipped`. Then `make skills`.
- **Leaves alone**: `Filing` (next `merge` in both modes, out of scope); the draft flag and the commit status (not read); `merge: owner` routing.
- **Test reaches the system**: `cmd/factory/mergeself_test.go` runs the built binary on a fixture repository with a fake `gh` first on `PATH` (as `cmd/factory/doneonbranch_test.go` does). `pr list` answers an open pull request for the item's branch. For `T-035 AC-4`, `factory status --json` and `factory next --json` read `shipped`, next `sf-ship` under `merge: self`; the same fixture under `merge: owner` reads next `merge`, and `factory next` does not name it. For `T-035 AC-3`, the fake answers `MERGED`, the base holds the item's `status: done`, and `status --all --json` reads `done` and never `shipped` or `merge`, also after the branch is merged into the base and left in place. State-level cases go in `internal/state/mergeself_test.go`.
- **Keeps**: "a new state is derived, never set" (logical view). No new state, only a next.
- **Uses**: the logical view's state extension point, at `Engine.next` rather than `nextStep`, since the edge depends on the adapter.

### Stage 2: decisions the branch adds are judged on the branch before it merges (AC-1, AC-5)

- **Change**: a new `internal/state/branchdecisions.go` with `Engine.BranchDecisions(ref) []BranchDecision` (ID, Path, Blob at ref, Status at ref, the verdict and whether it is current). It lists the `D-NNN.md` files directly under the decisions directory that the branch **adds** against its merge-base with the base (`git diff --name-only --diff-filter=A <mb> <ref> -- <dir>/`, which excludes `judgments/`). A decision is **owed** when its status at ref is `proposed`, or when a verdict file exists for it, and no current `accept` or `supersede` verdict at ref pins its blob **at ref** (`Engine.current(v.SHA, ref, path)`). A current `person` verdict makes the item `NeedsPerson`.
  - In `Engine.Of`, under `merge: self`, with `Runs("owner")` and a decisions directory, the check runs on `Built`, `Verified` and `Shipped` (after `conflicted`). An owed decision routes next to `sf-judge-owner` (the `routedNext` path), with a note per owed decision. A current `person` verdict is `NeedsPerson` (next `person`), with its findings as notes, before any owed route.
  - The check runs from `Built` on, so a judge's commit on the branch, which makes the tests verdict stale (Facts), lands before the tests judge runs, not after it.
  - `brief.Build`: when the step is `sf-judge-owner` on an item and `BranchDecisions` lists owed ones, it adds a part `branch decisions` (closed with `mark`). That part names the ref (the item's branch) and, for each owed decision, its path, its blob at the branch and its text, fenced.
  - `steps/judge-owner.md`: a third section, "A decision on an item's branch". Work on the item's branch in its worktree. Accept, supersede or person as for a base decision. Write `{{.Decisions}}/judgments/D-NNN.md` on that branch with `sha` the decision's blob **after your last edit** (`git hash-object`; for a supersede, the old decision's blob after setting it `superseded`). Commit `docs(<ID>): owner judged D-NNN`, push the item's branch. Every owed decision of the branch in one session. `from` gains `built, verified, shipped`, and `to` gains the same. Then `make skills`.
- **Leaves alone**: `decisionRows` and `NextReady`'s decision part (a branch decision is not a row; it routes through its item's row); decisions the branch only edits; the base-decision currency rule; `merge: owner`.
- **Test reaches the system**: `cmd/factory/mergeself_test.go` with the same fake `gh` (open pull request). The fixture item's branch adds `docs/decisions/D-9.md` (`**status**: proposed`).
  - `T-035 AC-5`: `factory status --json` reads next `sf-judge-owner`; `factory brief T-1` names the branch and `git rev-parse <branch>:docs/decisions/D-9.md`'s blob and says to write the verdict on the branch. After a commit of an `accept` verdict pinning the post-edit blob, the item reads `shipped → sf-ship`. A `person` verdict reads `needs-person`, next `person`, and `factory brief T-1` refuses (no session step), so no brief tells a session to merge it.
  - `T-035 AC-1`: an open, green pull request (the fake answers `isDraft: false`, and the test names that the engine does not read it) whose branch adds a decision with a current `supersede` verdict reads next `sf-ship` in `status` and `next`, and one with a stale verdict (the decision edited after it) reads `sf-judge-owner`.
- **Keeps**: "a verdict enters only as a file on the branch the engine reads" (logical view); "judge after, by state" (process view): the judge on an item is counted by its state and its next, as D-037 says.
- **Uses**: the logical view's verdict extension point (`Engine.DecisionVerdict` at a ref, currency through `Engine.current`); the process view's "Judges" row (a step picked by its next).

### Stage 3: under `merge: self` the ship brief merges a green pull request, and only then is `gh pr merge` allowed (AC-2, AC-8)

- **Change**:
  - `mergeRule` (`internal/brief/brief.go:533`) under `self` with a forge says to merge with `gh pr merge <number> --merge` only when all of these hold:
    - `factory state <ID>` reads `shipped`, next `sf-ship`, with no `gate ran … behind` detail in `factory status` (the gate ran on the branch merged with the base's current tip, after `git fetch`).
    - `gh pr view --json isDraft` is false.
    - The head's `factory/gate` status is `success` (`gh pr checks`).
  - If the base moved, or the forge refuses because the branch is behind, the session merges the base, runs the gate again from step 1, runs `factory pr`, and tries once more. A red gate leaves the draft as it is and says why. The `owner` sentences stay word for word.
  - `brief.Build` prints `- Gate ran N commits behind <base>` under "Where the item stands" when `GateBehind > 0`.
  - `checkSession` and `toolRe` (`internal/runner/runner.go:1067`, `:1079`): a rule may name a subcommand, `Bash(gh pr merge:*)`, checked by its first word against `SafeCommands` and `--allow-cmd` as now.
  - Under `merge: owner`, `Runner.claude` always passes `--disallowedTools "Bash(gh pr merge:*)"`. Claude Code's deny wins over any allow, `Bash(gh:*)` included.
  - Under `merge: self` nothing is denied, and an adapter rule `Bash(gh pr merge:*)` is kept only with `--allow-cmd gh`.
  - `steps/ship.md` step 7 keeps "if Claude Code's permission check refuses the merge, don't retry it another way".
  - `steps/judge-owner.md:79-81` says "the merge is the owner's under `merge: owner`; under `merge: self`, sf-merge merges it" (stage 5 makes that true; until then a judged row is not picked, as today).
  - `make skills`.
- **Leaves alone**: the `forge: none` sentences; what the engine reads.
- **Test reaches the system**:
  - `T-035 AC-2`: `cmd/factory/mergeself_test.go` runs `factory brief T-1 --step sf-ship` under `merge: self`, `forge: github`, and asserts it contains `gh pr merge` with `--merge`, the gate-on-the-current-tip condition and the `factory/gate` `success` condition. `internal/runner` runs `Runner.Step` with a fake `claude` that writes its argv to a file, an adapter rule `Bash(gh pr merge:*)` and `AllowCommands: ["gh"]`. `--allowedTools Bash(gh pr merge:*)` is passed, and no `--disallowedTools` names it.
  - `T-035 AC-8`: under `merge: owner`, the brief of every item step on a shipped fixture holds no `gh pr merge` and says the owner merges. With `Bash(gh:*)` and `--allow-cmd gh`, the fake `claude`'s argv carries `--disallowedTools Bash(gh pr merge:*)`.
- **Keeps**: "the operator, not the repository, widens permissions" (physical view); the engine runs no repository command.
- **Uses**: the brief's step rendering (`Ctx.Merge`) and the runner's session settings, no new part.

### Stage 4: `factory run` merges one at a time and the other re-ships on top (AC-7)

- **Change**:
  - `runner.Step`: under `merge: self`, a ship session that ends `shipped` with its own skill still next (the pull request left open: red, a draft, or refused) is logged `advanced`. `Result` gains `Held bool`, and `Run` adds the item to `skip` for the rest of the run. So the runner does not resume the session three times, or loop on a red draft. The next `factory run` tries it again.
  - `steps/ship.md` `to` gains `planned` (a stage merged, the base's plan next) and `make skills`.
- **Leaves alone**: any lock or merge queue on the forge; the order of `pick`.
- **Test reaches the system**: `internal/runner/mergeself_test.go` (`T-035 AC-7`), with an engine whose `LookupPR` is a fake (as `reviewEngine` at `internal/runner/runner_test.go:596` injects it).
  - Two items, both shipped with an open pull request on one base tip under `merge: self`, `forge: github`.
  - A fake `claude` records `start <id>` and `end <id>` lines to a file. For the first ship it merges the branch into the bare origin's `main` (`git push`) and flips the fake's state to `MERGED`.
  - `Run(ctx, 2, 0)`: the log reads `start A, end A, start B, end B`, never two starts in a row. The second prompt carries `Gate ran 1 commit behind` and the merge-the-base sentence, and B's state between the two reads `shipped`, next `sf-ship`, `GateBehind` 1.
  - A third case: a ship that leaves the pull request open is run once (no resume) and skipped.
- **Keeps**: "one session per item at a time", "bounded" (process view). The new skip adds a bound.
- **Uses**: the runner's `Result` and `skip`, no new runtime piece.

### Stage 5: the factory merges a judged decision's pull request (AC-6)

- **Change**:
  - A new step, `steps/merge.md`:
    - frontmatter: `step: merge`, `skill: sf-merge`, `model: sonnet`, `effort: low`, `from: [judged]`, `to: [decided]`, `back: [proposed]`, `reads: [read_first]`.
    - body under `merge: self`: `gh pr view docs/{{.ID}}-judge --json state,isDraft,mergeable,statusCheckRollup`; merge with `gh pr merge docs/{{.ID}}-judge --merge` once every check reported is green (none is green: it carries no `factory/gate` and no evidence, which are not required); then `git fetch` and `factory state {{.ID}}` reads `decided`. If the pull request no longer merges, stop: the row reads `proposed`.
    - body under `merge: owner`: "Don't merge: the owner does. Give the owner the pull request's URL."
    - `steps.Ctx` gains `MergeBy` (`self`/`owner`).
  - `brief.Build`: a decision whose next is `merge` is briefed with that step, in both modes, instead of refused.
  - `state.decisionOf`: under `merge: self`, a judged row whose branch does not merge into the base (`e.mergeTree`) reads `Proposed` with a `conflicts with <base>` note, so its next is `sf-judge-owner`.
  - `NextReady` and `runner.pick` take a `Judged` row under `merge: self` as they take a proposed one; under `owner` they skip it.
  - `steps/judge-owner.md` decision mode: if `docs/{{.ID}}-judge` exists (the row read `proposed` because it no longer merges), switch to it, merge `{{.Base}}`, resolve, and judge again on the new tip.
  - `state.routed` gains nothing: `merge` is a `nextStep` value, and `steps.Get("merge")` finds the step by its `step` name.
  - `make skills` writes `skills/sf-merge/SKILL.md`.
- **Leaves alone**: `Filing` (next `merge`, not briefed); base-decision currency.
- **Test reaches the system**: `cmd/factory/mergeself_test.go` (`T-035 AC-6`), on the owner-judge fixture (`cmd/factory/ownerjudge_test.go:22` `ownerRepo`) with a pushed `docs/D-1-judge` carrying an `accept` verdict and a fake `gh` answering its open pull request.
  - Under `merge: self`, `factory status --json` reads `judged`, next `merge`; `factory next` prints `D-1`; `factory brief D-1` holds `gh pr merge docs/D-1-judge --merge` and says no `factory/gate` or evidence is required.
  - After a base commit that conflicts with the branch, the row reads next `sf-judge-owner`.
  - Under `merge: owner`, `factory next` skips it and `factory brief D-1` says the owner merges.
  - In `internal/runner`, `pick` returns `D-1` under `self` and not under `owner`.
- **Keeps**: D-055's decision-row rules; "a new state is derived, never set" (no new state).
- **Uses**: the logical view's step extension point (`steps/<name>.md`), and the process view's judge row (picked by next).

### Stage 6: this repository merges its own green work (AC-9)

- **Change**:
  - `.claude/factory.yml`: `merge: self`; `allowed_tools` gains `"Bash(gh pr merge:*)"`, `"Bash(gh pr view:*)"`, `"Bash(gh pr checks:*)"`, and the comment says they are kept only with `--allow-cmd gh`.
  - `CLAUDE.md:24`: "The factory merges green work (`merge: self`, D-054 §6): the ship step merges its pull request once the gate is green on the base's tip and the owner judge has judged its proposed decisions. Open it green, with the evidence table."
  - `docs/vision.md`:
    - `:13` drops "To keep the merge decision."
    - `:52` becomes "Time from a pull request opening to its merge | reported per item; no target; on a `merge: owner` repository it is owner time | `factory log --outcomes` (T-019), from the forge".
    - `:65`'s "(a)" ends "with no stop for the owner".
  - `docs/process.md`:
    - §5 says the ship step merges under `merge: self` and the owner reads the status under `owner`.
    - `:71` reads "Merge | the ship step under `merge: self` (this repository), the owner under `merge: owner`".
  - `docs/architecture/physical-view.md:63`: "Merging": `owner` merges nothing from a session (`--disallowedTools`), `self` merges only with `--allow-cmd gh`.
  - The process view's judge row gets the owner judge on an item's branch and `sf-merge`; the logical view's states table gets `shipped → sf-ship` and `judged → merge` under `self`.
  - A new scenario, `docs/architecture/scenarios/T-035.md`.
  - `docs/design.md`'s graph, where it shows `shipped → merge`.
  - The gotchas listed below.
- **Leaves alone**: `examples/*.yml` (their own merge rule stays); `docs/decisions/D-004.md` (superseded by D-054, not edited).
- **Test reaches the system**: `tools/process` (or `cmd/factory/readfirst_test.go`'s pattern of reading the checkout) `T-035 AC-9`.
  - It parses the checkout's `.claude/factory.yml` with `adapter.Parse` and asserts `Merge == "self"`.
  - It builds `factory brief <ID> --step sf-ship` on a fixture using that adapter's merge and forge, and asserts the AC-2 sentence.
  - It reads `docs/vision.md` and asserts it lacks "To keep the merge decision" and "except the merge", and holds the new measure row.
  - The merge of this stage's pull request is the owner's: the adapter on the base is still `owner` until it lands.
- **Keeps**: D-010 (read from the base; the switch takes effect when it merges).
- **Uses**: the adapter field as it is.

## Decisions to record

One decision file, written in stage 1's first commit with an id from `factory next-id D`, `**status**: proposed`, Supersedes: nothing (D-054 §6 already supersedes D-004 §3). Draft:

> # D-NNN — Under merge: self the ship step merges a green pull request, the owner judge judges a branch's decisions on that branch, and factory run merges one at a time
>
> **Context**: D-054 §6 makes merging the factory's once the owner judge has judged a pull request's proposed decisions; T-035 carries it out. The engine never grades (D-001) and the operator alone widens permissions (D-010).
>
> **Decision**:
> 1. The merge is a session's, never the engine's (agent's choice): the ship step, through `mergeRule`, and for a decision's pull request a step of its own, `sf-merge` (`steps/merge.md`), cheap (sonnet, low). The judge's session does not merge as well: the judge and the merge stay separate steps, so the judge's `to` stays `judged`.
> 2. Under `merge: self` with a forge, `shipped` reads next `sf-ship` whatever the pull request's draft flag or `factory/gate` status (agent's choice). The engine reads neither; the session does, merges only when `factory state` reads `shipped → sf-ship` with no gate-behind detail, the pull request is not a draft and its head's `factory/gate` is `success`, and otherwise runs the gate again or leaves the draft. A merge commit, `gh pr merge --merge` (agent's choice), so `log --outcomes` and `gate --base` read it on the base's first-parent history; the branch is not deleted (agent's choice), since a merged branch no longer claims its item.
> 3. A decision an item's branch **adds** is judged on that branch (agent's choice): the verdict is `<decisions>/judgments/D-NNN.md` on the branch, its `sha` the decision's blob **after** the judge's last edit, as for an item's owner verdict and unlike a base decision's (pinned before). A pre-edit pin would be stale the moment the judge accepts. It is owed while its status at the branch reads `proposed`, or a verdict for it exists, and no current `accept` or `supersede` pins its blob there; a current `person` makes the item `needs-person`. The check runs under `merge: self` with the owner judge, from `built` on, so the judge's commit (outside `items_dir`) lands before the tests judge, not after it; one session judges every owed decision of the branch. A branch decision is not a decision row. A decision the branch only edits is not judged on the branch.
> 4. "One at a time" is `factory run`'s sequence (agent's choice): one session at a time, a fetch before each pick, and under `merge: self` `factory next` and `pick` take a judged decision and a `shipped` item before a ready one. No lock and no forge merge queue. A ship that leaves its pull request open is logged advanced and skipped for the rest of the run, so a red draft costs one session per run, not four.
> 5. Under `merge: owner` the runner always passes `--disallowedTools "Bash(gh pr merge:*)"` (agent's choice); under `merge: self` an adapter rule may name a subcommand, `Bash(gh pr merge:*)`, kept only when the operator passes `--allow-cmd gh`.
> 6. Under `merge: self`, a judged decision whose branch no longer merges into the base reads `proposed` again, next `sf-judge-owner`, which merges the base into `docs/D-NNN-judge` and judges again (agent's choice).
> 7. Filing and plan pull requests (`filing`, next `merge`) stay a person's; a follow-up item decides them (agent's choice).
>
> **Consequences**: an owner verdict on an item's branch makes its tests verdict stale when it lands after the judge, which point 3's ordering avoids for decisions the build adds. A decision added later (a ship fix) costs one more tests judge. `factory run` on this repository needs `--allow-cmd gh` to merge; without it a ship stops at a green pull request and says so. The vision's owner-time measure becomes time to merge.

## Verification

- Each stage: `make lint test`, then `make check` before the stage's commit; `go test ./steps -update` after any `steps/*.md` edit (then `make skills`; `make check` fails on drift).
- Stage 1: `go test -count=1 -run 'MergeSelf' ./cmd/factory ./internal/state`; by hand, `bin/factory --config <a copy of the adapter with merge: self> status` on this repository reads any open shipped pull request `→ sf-ship`.
- Stage 2: as above; `bin/factory brief <fixture ID>` in the test's repository shows the `branch decisions` part with the blob.
- Stage 3: `go test -count=1 -run 'MergeSelf|Permissions' ./cmd/factory ./internal/runner ./internal/brief`; by hand, `bin/factory brief <a shipped ID> --step sf-ship` under owner and under a self `--config` and diff the merge sentence.
- Stage 4: `go test -count=1 -run 'MergeSelf' ./internal/runner`.
- Stage 5: `go test -count=1 -run 'MergeSelf|OwnerJudge|StepsMatchTheGraph' ./cmd/factory ./internal/runner ./internal/state ./steps`.
- Stage 6: `go test -count=1 ./tools/process`; `make roadmap` still runs; `grep -n 'except the merge\|To keep the merge decision' docs/vision.md` prints nothing; `make check`.
- Through all: `bin/factory evidence T-035` names every AC-n by one test each.

## For the build session

- **The ship step's `to`/`from` change shows in the runner and in its tests.** The runner tests that use `Merge: "self"` use `Forge: "none"` (Facts): gate every new rule on `Forge != "none"` except the branch-decision check, which holds for a fast-forward too. Then check that `TestStepResumesUntilTheStateIsReached` and the other `forge: none` tests are unchanged.
- **A rule that keys on `Runs("owner")` changes fixtures with `judges:` unset** (gotchas, "A decision is a row only where…"): a fixture with a decisions directory and a branch decision under `merge: self` will route to the owner judge unless `judges:` leaves `owner` out.
- **The owner verdict for a branch decision pins the blob after the edit; the base decision's pins it before.** `judge-owner.md` must say both plainly in their own sections, or a judge reading one section applies the other's rule. The step's rubric line "The sha is the decision's blob before any edit" needs "(on the base; after the last edit on an item's branch)".
- **`brief.Build`'s refusal on a non-`sf-` next** (`internal/brief/brief.go:64-75`) is what keeps a `person` item from being briefed (AC-5). Don't widen the `merge` exception beyond decisions, or a `filing` item would be briefed as `sf-merge`.
- **`--disallowedTools` takes a list, comma or space separated**: pass it as `--disallowedTools` then one rule per argument, as `--allowedTools` is passed, and check a fake `claude`'s argv in the test, not the flag's effect.
- **A test that names the merge brief must not run `gh`**: the fakes answer unknown calls with exit 1 in `doneonbranch_test.go` but with nothing and exit 0 in `ship_test.go` (gotchas, `factory pr` runs `gh`). Add `pr view` and `pr checks` answers if a step's tool calls them; the engine itself should call neither.
- **Write into gotchas.md in the stage that makes them true**: the `--allow-cmd gh` requirement for merging (§ Running sessions, beside the `factory file` and `retro` lines); the branch-decision blob rule (§ The engine reads git); "a ship that leaves its pull request open is skipped for the rest of the run" (§ Running sessions); `shipped → sf-ship` under self means `factory status` no longer shows those as the owner's stop.
- **Stale docs for stage 6** besides those listed: `docs/architecture/README.md:32` says "seventeen states" (check the count is still right; no state is added here); the process view's judge row (`docs/architecture/process-view.md`, "Where new runtime pieces plug in") describes the ship's `to` as `shipped`, `done` or `commented`; physical view's `gh` row should name `gh pr merge` by a session.
- **This item's own pull request merges under `merge: owner`**: the adapter on the base flips only once stage 6 lands. The first `merge: self` run on this repository is the next item.

## Read first

- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/physical-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-031.md`
- `docs/process.md#5-ship-and-merge`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#reading-the-forge`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#writing-tests`
