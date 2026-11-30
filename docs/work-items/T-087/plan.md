# T-087 plan: A merge judge reads each shipped pull request against the repository's own merge rubric, and the ship step merges the ones it passes and leaves the rest open for the owner

## Owner questions

None.

## Answers taken

- **Kind and plan**: a feature, planned in three stages (the item's Notes, agent's choice; D-005 §3).
- **The engine grades nothing**: the rubric is the repository's file, the judge is a session, and its verdict is a file the engine and the tools only read (D-001, D-005 §1, §2). The engine never opens the rubric to route: it reads whether the adapter names one, and the verdict.
- **Read at the base**: the rubric file is read at `Adapter.Base`, never from the branch or the checkout, as review rules are (D-118 §1, §2; D-010). A branch cannot weaken its own merge rule.
- **`merge: owner`, and `merge: self` with no rubric, are unchanged** (the item's Scope). This repository's adapter names no rubric (`.claude/factory.yml:59`), so nothing routes differently here.
- **Merging under `merge: self` stays a tool's, after a session** (D-071 §1, §2; T-041): the merge judge does not merge; the ship step after a `merge` verdict reaches the `merge` tool through its `after:` list.
- **A shipped pull request the factory leaves to the owner reads next none with a DETAIL, and is not a `needs-owner` or `needs-person` row**: D-151 §3, §4's hand-off is the precedent (`State.OwnerReads`).
- **D-063 §2 is superseded only for an adapter that names a rubric**: the new decision says so; this repository stays as D-063 §2 left it (the item's Notes).
- No question reaches the owner: nothing here changes the vision's scope or a measure, spends money past the budgets, acts outside the repository, or touches safety, privacy or law. The one call that does (kaze-webapp merging without its owner) is kaze-webapp's own follow-up item and decision, out of this item's scope.

## Facts

Checked against the code at `feccb9a`.

- `merge:` is one string, `self` or `owner`, defaulting to `owner`: `internal/adapter/adapter.go:57-58`, `:568-570`. `Engine.MergesSelf` is `merge: self` with a forge (`internal/state/state.go:1711-1713`).
- The review file is the model for the new field: `Review string yaml:"review"` (`internal/adapter/adapter.go:106-112`), cleaned and refused by `checkReview` (`:207-224`), called from `Parse` (`:497`), which already refuses `gate_owner_exit` under `forge: none` after `defaults()` (`:483-487`). `defaults()` is `:548-591`.
- `adapter.KnownJudges` is `questions, tests, spec, owner` and `judges:` unset defaults to all of them (`internal/adapter/adapter.go:420`, `:561-563`). The logical view's extension point for a verdict says the judge's name is added there (`docs/architecture/logical-view.md:261`); this plan does not (D-A §3), so the departure is a decision.
- An open pull request's state: `case open:` in `Engine.Of` runs `openPR`, then `conflicted`, then `gateBehind`, then the D-151 hand-off (`ownerReads`), which sets `routedNext = "none"` (`internal/state/state.go:855-863`). `routedNext` replaces `next()`'s answer in the deferred block (`:738-744`). `next()` names `sf-ship` for `shipped` under `MergesSelf` (`:1700-1703`); `nextStep[Shipped]` is `merge` (`:64`).
- A skill named only through a route, not `nextStep`, must be in `state.routed` (`internal/state/state.go:83`), or `TestStepsMatchTheGraph` (`steps/steps_test.go:171-193`) cannot see that it needs a step file; conversely every `sf-` skill the engine names must have a step.
- `NextReady` under `MergesSelf` returns a `shipped` item whose next starts with `sf-` before any ready item (`internal/state/state.go:1768-1770`), so `sf-judge-merge` is picked as the merge queue is, and next `none` is never picked.
- Verdicts are read with `Engine.Verdict` (`internal/state/state.go:997-1011`); `Verdict` has `judge, verdict, sha, step_hash, release, model, effort` (`:921-936`). A current verdict is reported in `State.Verdicts` through `s.judged` (`:939-942`).
- Currency rules: `OnlyItemsChangedSince` (records; a clean base merge makes it false, `:1429-1440`), `OwnWorkUnchangedSince` (the tests verdict; a clean base merge and bookkeeping paths keep it, `:1455-1502`).
- The tests verdict at an open pull request is checked by `openPR` → `tested` (`:1172-1186`, `:1050-1092`); an items-only commit (a verdict's own) keeps it current. The pull request body's `## Tests judge` section names the last commit outside `items_dir` (`namesHead`, `:1146-1163`), so a verdict commit in `items_dir` leaves the item `shipped`.
- The hand-off check `HandedOff` reads `gate.md`'s frontmatter at a ref and its committing commit (`internal/state/state.go:1611-1636`); `gateBehind` reads the record's `sha` against the base (`:1555-1579`). The state package does not import `tools`; `tools.GatePass` (`internal/tools/pr.go:284-294`) is the pass check `pr` uses.
- The merge tool: refuses unless `merge: self` (`internal/tools/merge.go:43-45`), reads `e.Of` (`:46`), declines `OwnerReads` (`:62-64`), then asks the forge `pr view` for number, state, draft, mergeable, head, files, checks (`:76`), and for an item reads `factory/gate` at the head (`:124-131`) before `gh pr merge <N> --merge` (`:133`). It never reads the body.
- `factory pr` builds the body from the template and `ship-notes.md` (`internal/tools/pr.go:72-101`, `:116-124`), then appends the sections it writes (`:150`), and publishes it (`:152-176`). It never reads which box is ticked (D-149 §2, D-154 §3). It already reads `Engine.HandedOff` for its Gate section (`:239`).
- The gate tool always fetches, merges the base and runs `commands.gate` (`internal/tools/gate.go:129-160`); nothing skips it today.
- The ship step's `after:` is `[gate, pr, merge]` (`steps/ship.md:11`); the by-hand merge instruction is `mergeRule` (`internal/brief/brief.go:654-661`).
- The runner: a step at a `to` state whose own skill is no longer next is `advanced` (`internal/runner/runner.go:459-464`); a ship that leaves `shipped`, next `sf-ship`, under `MergesSelf` is `Held` and skipped for the run (`:465-471`, `:808-810`).
- The brief: a part is a `reads` key guarded by `wants` and closed with `mark` (`internal/brief/brief.go:305-308` for `item`; the review part read at the base, `:107-113`). `judgedBy` stamps `step_hash`, `release`, `model`, `effort` into the step's context (`:649-652`). `Engine.ChangedPaths` is `git diff --name-only <base>...<ref>` less bookkeeping (`internal/state/review.go:14-23`).
- Step tests that list steps by name: `steps/locked_test.go:17` (no `gh`, `factory pr`, `factory gate` in a runner brief; the list must gain `judge-merge`, and `:29` the steps that say "the runner push"); `steps/order_test.go:70` holds exactly three steps with `judges:` set.
- This repository's `checks:` has `steps/judge-*.md` (`.claude/factory.yml:12`): `steps/judge-merge.md` is a check path, so the branch adding it needs a decision that names it (D-117), or `factory pr` reports it under `## Checks changed` unexplained.
- Fixtures to copy: `cmd/factory/mergetest/gateowner_test.go:15-28` (a fake `gh` that logs every call and copies the `pr edit` body) and `:30-92` (BUG-024 AC-3: shipped, next none, DETAIL, `next` skips, merge declines); `internal/runner/gateowner_test.go:98` (a run with fake `claude` and `gh`).
- kaze-webapp's template (`.github/pull_request_template.md`, read-only on this machine) has `## Risk classification` with two top-level checkbox lines, `- [ ] **Low risk** — …` and `- [ ] **High risk** — any of the following:`, the second followed by plain `- ` sub-bullets, and a `<!-- Tick exactly one. -->` comment.

## Stages

### Stage 1: the field, the judge step and the shipped routing (AC-1, AC-3)

Adds or changes:

- `internal/adapter/adapter.go`: `MergeRubric string yaml:"merge_rubric"`; `checkMergeRubric` (empty is none; refused when absolute, holding `..`, blank or `.`, and under `merge: owner` or `forge: none`), called from `Parse` after `defaults()`. Not added to `KnownJudges` (D-A §3). `Adapter.MergeJudged()`: `merge: self`, a forge and a rubric named. `examples/*.yml` gain a commented line.
- `internal/state/merge.go` (new): `Engine.MergeVerdict(ref, id) (v Verdict, current bool, note string)` reading `judgments/merge.md` with `Engine.Verdict`, extended with `box` and `reason` fields on `Verdict` (yaml `box`, `reason`; json omitempty); current when `verdict` is `merge` or `hold` (case-folded) and `OwnWorkUnchangedSince(sha, ref)` holds (D-A §5). `mergeRoute(s, ref, id)` sets the next for a `shipped` item when `MergeJudged()`: no current verdict and a gate record at `ref` that is a current pass (`result: pass`, `OnlyItemsChangedSince(sha, ref)`, read as `HandedOff` reads it) → `sf-judge-merge`, note `no current merge verdict: the merge judge reads the pull request next`; no current verdict and no current passing gate record → the usual `sf-ship`, note `the merge judge waits on a current passing gate record`; `hold` → `none`, `State.MergeHeld = true` (`merge_held` in `--json`), note `the pull request waits on the owner: the merge judge holds it at <sha>: <reason>`; `merge` → the usual `sf-ship`, note `the merge judge passed it at <sha>: <reason>`. A current verdict goes into `State.Verdicts` (`s.judged`).
- `internal/state/state.go`: in `case open:`, after the hand-off check, `if s.State == Shipped && !s.OwnerReads && e.Adapter.MergeJudged() { routedNext = e.mergeRoute(...) }` (only when the route returns non-empty); `"sf-judge-merge"` in `routed`.
- `steps/judge-merge.md` (new) and `skills/sf-judge-merge/SKILL.md` (generated, `make skills`): `from: [shipped]`, `to: [shipped]`, `after: [push]`, `model: sonnet`, `effort: medium`, no `judges:` (`steps/order_test.go:70`), `reads: [item, read_first, diff, notes, rubric]`. The step: read the rubric, the diff, the ship notes (with the box they tick) and the item; apply only the rubric's rules; write `<items>/<ID>/judgments/merge.md` with frontmatter `judge: merge`, `verdict: merge | hold`, `sha` (the head read before judging), `box` (the box the rubric gives, verbatim from the template's checkbox label, empty when the rubric gives none), `reason` (one line), and the `judgedBy` stamps; the body a table `| Rule | Applies | Reading |`, then one `- ` finding line per rubric rule the verdict rests on, each naming that rule. A rubric missing from the brief, or one that does not decide this change, is `hold` with that reason. Change no file but the verdict; one commit; the runner pushes.
- `internal/brief/`: three parts guarded by `wants`: `rubric` (the file at `Adapter.Base`, fenced, with `## The merge rubric (<path> at <base>)`; missing at the base is a `factory: merge rubric: …` note and the section says so), `diff` (`git diff --stat` and the patch of `<base>...<ref>` less `WorkPathspec()`, the patch cut at 100 000 bytes on a line boundary with the command to read the rest, D-A §6), `notes` (`<items>/<ID>/ship-notes.md` at `ref`, or "There is none").
- Docs in the same commit: `docs/architecture/logical-view.md` (the field, the step, `merge_held`, the verdict values, the extension-point row's exception), `docs/architecture/process-view.md` (the merge judge in "Judges" and its done states), `docs/design.md`'s graph, `docs/architecture/scenarios/T-087.md` (new), `docs/decisions/D-A.md` (next free id), `docs/gotchas.md` (the traps below).

Tests and how they reach the system:

- `internal/adapter/mergerubric_test.go`, `T-087 AC-1`: `Parse` takes `merge_rubric` under `merge: self`, refuses it under `merge: owner`, `forge: none`, an absolute path and `..`.
- `internal/state/mergejudge_test.go`, `T-087 AC-3`: on a fixture repository (an open pull request through a fake `LookupPR`, a passing tests verdict, a current passing `gate.md`), each of: no verdict → `shipped`, next `sf-judge-merge`; `hold` → `shipped`, next `none`, `MergeHeld`, a note with the reason; `merge` → next `sf-ship`; a commit outside `items_dir` after the verdict → next `sf-judge-merge` (stale); the verdict's own commit inside `items_dir` → the tests verdict and `gate.md` still current (state `shipped`, `GateBehind` 0, `OnlyItemsChangedSince` true); no rubric named → next `sf-ship` and no `sf-judge-merge`.
- `cmd/factory/statustest/mergejudge_test.go`, `T-087 AC-3`: `factory status` prints the held item with next none and the DETAIL with the reason; `factory next` does not name it.
- `steps/steps_test.go` addition and `internal/runner/mergejudge_test.go`, `T-087 AC-1`: the step file exists and its skill matches (`make skills` drift test); `factory step T-1` with a fake `claude` that copies its prompt to a file and commits a `merge.md`: the prompt holds the item, the diff (a changed path's hunk), `ship-notes.md`'s text and the rubric's text from the base (a branch edit of the rubric does not show), the brief names each part, and the item then reads next `sf-ship`.

Leaves alone: the merge tool, `factory pr`, the gate tool, `steps/ship.md`, `.claude/factory.yml`. Mergeable alone: with a rubric named, a `merge` verdict routes to the ship, whose merge tool merges as today; a `hold` reads next none, so nothing merges it.

### Stage 2: the merge tool reads the verdict, `factory pr` re-ticks the box, the gate is not run again (AC-2, AC-4)

Adds or changes:

- `internal/tools/merge.go`: for an item when `MergeJudged()`, after the `OwnerReads` case and before `pr view`: no current verdict → `merge: no current merge verdict at <ref's short sha>; not merged: the merge judge reads it, or the owner merges it`; `hold` → `merge: the merge judge holds it: <reason>; not merged: the owner merges it`. Exit 0, no forge call. A `merge` verdict goes on to today's checks; the body is never read.
- `internal/tools/pr.go`: `retick(body, box, reason)` applied to the body after the notes and the missing template sections are in it and before `## Decisions`, only with a current `merge` verdict that names a `box`: find, outside fences and HTML comments, the first top-level checkbox line (`- [ ]`, `- [x]`, `* [ ]`, `* [x]`, any case of `x`) whose label, with `*`, `_` and backticks stripped and case and blanks folded, starts with the box folded the same way; in that line's `## ` section set it `[x]` and every other top-level checkbox `[ ]`; when that changed a tick, add after the section's last checkbox line (and its indented sub-bullets) one line `Re-ticked by the merge judge (\`<items>/<ID>/judgments/merge.md\`): <reason>`. No matching box: the body as built, and a Not checked line `- The merge judge's box "<box>": no checkbox in the body reads it`. No sha or date in the line (D-024 §2, `shipped.md` stays the same across runs).
- `internal/tools/gate.go`: for an item, after the fetch: when `MergeJudged()`, the merge verdict at `HEAD` is current `merge`, and `gate.md` at `HEAD` passes (`GatePass`) at a `sha` the base's tip has no commit past (`GateBehind` 0), print `gate: the record at <sha> passes at <base>'s tip and the merge judge passed the branch; not run again` and exit 0 with no commit (D-A §7). Otherwise as today.
- `steps/ship.md` and `internal/brief/brief.go`'s `mergeRule`: under a current `merge` verdict, the ship changes nothing and ends (runner), or runs `factory pr <ID>` then merges (by hand); a `hold` is never merged by the session; the session never writes or edits `judgments/merge.md`. `make skills`.
- Docs: `docs/architecture/process-view.md` (the ship after a merge verdict, the gate tool's skip), `docs/architecture/development-view.md` if a file is added, `docs/architecture/scenarios/T-087.md` (the second half of the path), `docs/process.md` §5 (one sentence on the merge judge).

Tests and how they reach the system:

- `cmd/factory/mergetest/mergejudge_test.go`, `T-087 AC-2`: with the adapter naming a rubric and a fake `gh` (copied from `gateowner_test.go:15-28`): a current `merge` verdict on a body ticking `High risk` → one `pr merge 7 --merge` in the log; `hold` → no `pr merge`, exit 0, stdout's `merge:` line holds the reason; no verdict → no `pr merge`, the line says no current verdict; a verdict made stale by a commit outside `items_dir` → as none; no rubric named → `pr merge` as today.
- `cmd/factory/prtest/mergejudge_test.go`, `T-087 AC-4`: ship notes filled from kaze's template shape ticking `High risk`, a current `merge` verdict with `box: Low risk`: the body `pr edit` sends ticks `**Low risk**` alone, carries the re-tick line with the reason once, and holds `## Risk classification` once; a `hold`, or no verdict, leaves the notes' tick; a run twice gives the same body.
- `internal/runner/mergejudge_test.go`, `T-087 AC-4`: `factory step` of `sf-ship` after a `merge` verdict, with a fake `claude` that commits nothing: the gate tool's line says not run again and `gate.md`'s blob is unchanged, `pr` then `merge` run in that order (the fake `gh` log), the item reads `done`; and the `sf-judge-merge` step's commits, `git diff --name-only <tip before>..<tip after>`, are only `<items>/T-1/judgments/merge.md`.

Leaves alone: the state routing (stage 1), decisions' pull requests (`merge.go:92-123`), `merge: owner`, the template-filling rules of D-149 and D-154.

### Stage 3: one run, end to end (AC-5)

Adds `internal/runner/mergejudge_test.go`'s `T-087 AC-5` (or `factory run` in `cmd/factory/sessiontest` if that is where a run with `--allow-cmd gh` is set up; follow `internal/runner/gateowner_test.go:98`): a fixture with two verified items under an adapter with `merge: self` and `merge_rubric: docs/merge-rubric.md`; fake `claude` dispatching on the prompt's first line (`# sf-ship`, `# sf-judge-merge`), the merge judge writing `merge` with `box: Low risk` for the item whose diff is additive and `hold` for the one whose diff touches `db/migrate/`; a fake `gh`. One `factory run`: the first item's body is re-ticked `Low risk` with the reason and one `pr merge` is logged for it; the second stays open, read `shipped`, next none; the run log shows exactly one `sf-ship` and one `sf-judge-merge` session for the held item; a second `factory run` starts no session for it. The scenario file names the test. Mergeable alone: test and scenario only.

## Decisions to record

### D-A — A merge judge reads each shipped pull request against a rubric the adapter names, read from the base; its `hold` leaves the pull request to the owner, its `merge` lets the ship merge it whatever box it ticks

**Origin**: T-087's item and plan, under D-005; every point is the agent's choice unless it says otherwise.

**Context**: `merge:` is one value per repository (D-063 §2). kaze-webapp keeps a person on every merge (`merge: owner`, its D-076) though its owner wants the factory to merge what its own rules allow and leave the rest to them. Nothing reads a pull request's risk box (D-149 §2, D-154 §3).

**Decision**:

1. **The field.** `merge_rubric: <path>`, unset by default, names one markdown file, read at `Adapter.Base`, never at the branch or the checkout (as D-118 §1, §2). `adapter.Parse` refuses a path that is absolute, holds `..`, or is blank, and the field under `merge: owner` or `forge: none`. A path field beside `merge: self`, not a third `merge:` value, so every reader of `Merge == "self"` keeps its meaning. (agent's choice)
2. **The judge.** `sf-judge-merge` (`steps/judge-merge.md`, sonnet at medium, the adapter's `models:` may override), from `shipped` to `shipped`, reads the item, the branch's diff against the base less `items_dir` and the bookkeeping paths, `ship-notes.md` (the body's risk box as the session ticked it: the engine reads git, not the forge, D-071 §2) and the rubric. It applies the rubric's rules and none of its own; the engine never opens the rubric to route. It writes `<items>/<ID>/judgments/merge.md`: `verdict: merge | hold`, `sha` (the head it read), `box` (the rubric's box, a checkbox label of the template), `reason` (one line), the `judgedBy` stamps, a rule table, and one finding line per rule it rests on. It changes no other file. (agent's choice)
3. **Who runs it.** It runs whenever the adapter has `merge: self`, a forge and a rubric; `judges:` does not list it and `adapter.KnownJudges` does not gain it, so a repository that names no rubric gets no merge judge even with `judges:` unset. This departs from the logical view's "a verdict" extension point, which adds the judge to `KnownJudges`. (agent's choice)
4. **The route.** For an open pull request that reads `shipped` and is not a D-151 hand-off: no current merge verdict and a gate record that is a current pass → next `sf-judge-merge`; no current verdict and no such record → next `sf-ship`, which runs the gate first; `hold` → next `none`, `merge_held`, a DETAIL with the reason, like D-151 §3: not a `needs-owner` or `needs-person` row, the pull request stays open and the line goes on; `merge` → next `sf-ship`. The values are `merge` and `hold`, not `pass | fail | owner`: `owner` routes to the owner judge (D-005 §5, D-054 §1), and a `hold` never does. (agent's choice)
5. **Currency.** The verdict pins a commit and is current while `OwnWorkUnchangedSince(sha, head)` holds (D-041): a commit of the branch's own outside `items_dir` and the bookkeeping paths makes it stale; its own commit, the gate's record and the ship notes do not; a clean merge of the base does not either, since the branch's own diff is what the judge read. A pull request whose body was re-ticked keeps it. (agent's choice)
6. **The brief.** Three parts, `rubric`, `diff`, `notes`; the patch is cut at 100 000 bytes with the command to read the rest; the `--stat` is whole. A rubric missing at the base is a note on `factory brief`'s stderr and the step holds. (agent's choice)
7. **After a `merge` verdict.** The ship step runs `factory pr <ID>`, which ticks the verdict's box alone in the body's risk section and adds one line with the judge's reason when that changed a tick, then the `merge` tool, which merges whatever box the body ticked. The gate tool does not run again when the gate record is a current pass at the base's tip and a current `merge` verdict covers the head; a base that moved still reruns it. Under `hold` or no current verdict the `merge` tool makes no `gh pr merge` call, exits 0 and says why. (agent's choice)
8. **D-063 §2.** A rubric is a per-pull-request rule the repository writes, judged by a session; it is not D-029 §8's rule by kind. This supersedes D-063 §2 only for an adapter that names a rubric.
9. **Check paths.** This branch adds `steps/judge-merge.md`, which this repository's `checks:` names through `steps/judge-*.md` (D-117): the merge judge's rubric of what good looks like is a check the branch adds, reviewed here. This repository's adapter names no rubric. (agent's choice)

**Consequences**: a repository that names a rubric pays one sonnet session per shipped pull request (again after any code fix), and a held pull request waits for its owner with nothing else stopping. A rubric that decides nothing makes every pull request `hold`, as `merge: owner` does. The box the body ticks is no longer the merge rule for such a repository; the verdict is. kaze-webapp's adoption (its adapter, its rubric and the decision superseding its D-076) is its own item.

**Supersedes**: D-063 §2, for adapters that name a `merge_rubric` only.

## Verification

- `make test-fast` while working; `go test -count=1 ./internal/state ./internal/adapter ./internal/brief ./internal/tools ./internal/runner ./steps` per stage; `go test -count=1 ./cmd/factory/mergetest ./cmd/factory/prtest ./cmd/factory/statustest` for stages 1 and 2.
- `make skills` then `go test ./steps -update` only if the step's golden files say so; `make check` before the ship.
- `go test -count=1 -run 'T-087' ./...` lists every AC-1 to AC-5 subtest passing; `bin/factory evidence T-087` shows each criterion named.
- Manual: on a `make stage` clone (or a scratch fixture), with `merge: self` and `merge_rubric` in its adapter, `bin/factory status` on an open pull request with no verdict reads next `sf-judge-merge`; `bin/factory brief T-1` shows `## The merge rubric`, the diff and the ship notes; with a `hold` verdict committed, `bin/factory status` shows next none and the reason, and `bin/factory next` names another item.
- `bin/factory status` on this repository: no item reads `sf-judge-merge` (no rubric named here).

## For the build session

- **`steps/judge-merge.md` is a check path here** (`.claude/factory.yml:12`, `steps/judge-*.md`): write D-A with point 9 naming it before `factory gate`, or `factory pr` lists it under `## Checks changed` unexplained (D-117).
- **`steps/order_test.go:70` expects exactly three steps with `judges:`**: leave `judges:` off `judge-merge.md`.
- **`steps/locked_test.go:17` and `:29` list steps by name**: add `judge-merge` to the first list (its runner text names no `gh`, `git push`, `factory gate` or `factory pr`) and to the second (it says the runner pushes).
- **`sf-judge-merge` is routed, not in `nextStep`**: add it to `state.routed` (`internal/state/state.go:83`), or `TestStepsMatchTheGraph` will not require its step file and `Skills()` will not list it.
- **The new verdict fields `box` and `reason` go on `state.Verdict`**, json `omitempty`, so every other verdict's `--json` is unchanged; `brief/verdictfields_test.go` and `state/verdictfields_test.go` hold today's field set: check them.
- **Under the runner the first ship's `merge` tool runs right after `pr`, before any merge verdict exists**: its "no current merge verdict" line is the expected outcome there, and the ship ends `advanced` at `shipped`, next `sf-judge-merge`, not `Held` (`internal/runner/runner.go:459-471`): `Held` is only for next `sf-ship`. A test of the first ship should assert that.
- **The merge judge's verdict commit is in `items_dir`**: the tests verdict (`OwnWorkUnchangedSince`), `namesHead` (last commit outside `items_dir`) and the gate record (`OnlyItemsChangedSince`) all stay current, so the item stays `shipped`. A merge verdict written outside `items_dir` would send the item back to the tests judge; the step forbids it and AC-4 checks it.
- **The D-151 hand-off wins over the merge judge**: route only when `!s.OwnerReads`, or a hand-off draft would get a judge session.
- **Re-ticking must skip fenced blocks and HTML comments**, as `headingLines` does in `internal/tools/pr.go:632`; kaze's template has `<!-- Tick exactly one. -->` inside the section and sub-bullets under `High risk` that are not checkboxes.
- **The gate skip changes what a ship by hand sees**: D-151's Consequences say a ship by hand runs the gate again after its last commit; that stands, since the skip applies only under a current `merge` verdict with a passing record at the base's tip. Say so in `steps/ship.md` and in the gotcha.
- **Gotchas to write** (`docs/gotchas.md`, "The engine reads git, not your checkout"): a merge verdict stays current across a clean base merge and items-only commits; `hold` reads next none and is not a row; the rubric is read at the base, so a branch's edit of it is not obeyed; `factory status` on a merge-judged repository shows `sf-judge-merge` only once a current passing gate record exists.
- **Stale doc**: `docs/architecture/logical-view.md:261`'s "A verdict" row says the judge's name is added to `KnownJudges`; add the merge judge's exception there, citing D-A §3.

## Read first

- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/scenarios/T-035.md`
- `docs/architecture/scenarios/BUG-024.md`
- `docs/architecture/scenarios/T-045.md`
- `docs/process.md#5-ship-and-merge`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-151.md`
- `docs/decisions/D-118.md`
