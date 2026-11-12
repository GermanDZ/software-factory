# T-029 plan: A clean merge of the base keeps a passing tests verdict current, so the gate's merge does not send a judged branch back to the judge or open its pull request as a draft

**The item's scope wording does not work as written, said first.** Scope says to compare "the branch's diff against its merge base, outside `items_dir`, at the verdict's sha and at the head. Equal means current." Checked by hand on git 2.56.0 in a scratch repository: a branch changed line 2 of `f`, the judge pinned that commit, the base changed line 5 of `f` and added `g`, the branch merged the base cleanly. `git diff <mb>..<sha>` and `git diff <mb'>..<head>` (both outside the items directory) then **differ**, because the base's hunk shifts the branch's hunk header and context. Compared as text, a clean merge touching a file the branch touched would still read stale, which AC-1 does not allow. What the scope means, "the branch itself changed nothing more", is checked exactly by rebuilding the merge: `git merge-tree --write-tree <sha> <merge-base of base and head>` gives the tree a clean merge of the judged commit with the base the head has merged; the verdict is current when the head's tree outside `items_dir` equals it. In the same scratch repository that tree equalled the head's (0 paths), and one more commit of the branch's own made it differ (`f`). Draft decision point 1 below.

## Owner questions

None.

## Answers taken

- **The owner takes the new rule and accepts D-040 as drafted below, 2026-11-11.** The owner's answer, in this session: "Accept D-040". The build writes `docs/decisions/D-040.md` with `status: accepted` and "Accepted by: the owner, 2026-11-11", not `proposed`; if `factory next-id D` gives another id at build time, the decision keeps this text under that id and says the owner accepted it as D-040 in T-029's plan. The question as it was asked:

  > 1. **Keep D-021's rule (a base merge that brings code makes a tests verdict stale), or take this item's (a clean base merge keeps it current)?** The item asks for this question: the owner may prefer the current rule, since it is stricter, and the new one trusts the gate's `make check` after the merge to catch what the branch and the base do together, instead of a second judge run. Recommendation: take the new rule. The judge vouches for the branch's criteria and tests; the base's code was judged on its own; the gate and smoke records still go stale on any change (AC-3), so a pull request is never opened ready on a gate that did not run after the merge; and the old rule has cost a judge session on T-018 and T-019 and a draft on T-016's #38 with nothing new to judge. If the owner keeps the current rule, the item is closed as `parked` with no code change. Kept for the owner by the questions judge: case 5, a question the brief or the owner has already said to ask; the item's Notes (`docs/work-items/T-029.md`, Notes, first bullet) say "The owner may prefer the current rule, and that is the case for an open question in the plan", and the rule it would supersede is in accepted decisions (D-017 §1, D-021 Consequences, D-024 §1 and §4).
- The tests verdict's currency stays one helper that `state` (`Engine.tested`) and `pr` (`testsSection`) both call, as D-024 §1 has it; only its rule changes (D-024 §1, the item's Scope).
- The gate and smoke records keep `Engine.OnlyItemsChangedSince` as it is (the item's AC-3, D-021 §2 and §4).
- The engine still adds no check: the new rule reads git and compares trees, as the old one did (D-001, D-005).
- A branch plan commits only under `docs/work-items` (D-028); every doc fix found here is under For the build session.
- Rebuild the merge with `git merge-tree` rather than compare diffs (agent's choice, draft D-040 §1; the reason is at the top).
- Any conflict outside `items_dir` in the rebuilt merge makes the verdict stale, however it was resolved (agent's choice, D-040 §2). The item's Scope says "a conflict resolved differently from either side … means stale"; by its own diff rule taking either side changes the branch's diff too (dropping its hunk, or reverting the base's), so every resolution outside `items_dir` is stale under both readings, and this says so plainly. A conflict only inside `items_dir` (an item file both sides edited) does not count.
- The Not checked line names the branch's own commits and the merges whose tree differs from their parents' clean merge, never the base's commits (agent's choice, D-040 §3).

## Facts

- The tests verdict reads stale by `!e.OnlyItemsChangedSince(sha, ref)` in `Engine.tested` (`internal/state/state.go:546`), note "the tests verdict is stale: the branch changed since <sha7>" (`:547`); a current `pass` is `Verified` (`:549-551`).
- `OnlyItemsChangedSince` (`internal/state/state.go:581-592`): checks the sha is hex (`:583`), resolves it with `rev-parse --verify --quiet <sha>^{commit}` (`:586`), then `git diff --name-only <full> <ref> -- . :(exclude)<items_dir>` must be empty (`:590-591`). Its comment says a base merge that brings code makes it false (`:573-580`).
- `hasWork` already compares against the merge base with `<base>...<ref>` (`internal/state/state.go:685-686`), using `e.Adapter.Base`, the full ref (gotchas, "The adapter is read from origin's default branch first").
- `state.git` returns stdout together with an error that wraps `*exec.ExitError` (`internal/state/state.go:746-755`), so exit 1 from `merge-tree` (conflicts) can be told from a failure with `errors.As`.
- `git merge-tree --write-tree --name-only --no-messages <a> <b>` on a conflict prints the tree's oid on the first line, then the conflicted paths one per line, and exits 1 (checked by hand on git 2.56.0); clean, it prints only the oid and exits 0. `--write-tree` needs git 2.38 or later.
- `pr`'s Tests judge section calls the same rule: `case !e.OnlyItemsChangedSince(sha, head)` (`internal/tools/pr.go:323`), then names the commits with `git log --format=%h %s --abbrev=7 <sha>..<head> -- . :(exclude)<items_dir>` (`:324-325`), at most `maxUnjudged` = 10 (`:285`, `:331-333`), as "commits outside <items_dir> the judge never saw: …" (`:334`). That `log` lists the base's merged commits and the clean merge commit itself (checked by hand: `git log <sha>..<head> ^main` still listed "Merge branch 'main' into br"; `--no-merges` dropped it). This is T-016's #38 Not checked.
- The current case's text: "It covers <h>: only <items_dir> changed since." (`internal/tools/pr.go:338`). Under the new rule that sentence is false after a clean merge; it needs new words.
- The gate record's currency: `env.Engine.OnlyItemsChangedSince(rec.SHA, head)` (`internal/tools/pr.go:172`); the smoke's: `OnlyItemsChangedSince(rec.SmokeSHA, head)` (`:262`). Neither changes (AC-3).
- `outcome` reads the tests verdict at the merge without its currency (`internal/outcome/outcome.go:225-227`); it does not change.
- An existing test asserts the old rule and will fail: `cmd/factory/ship_test.go:985` "BUG-008 AC-1: … or stale through a base merge …", case "a base merge that brings code" (`:999-1006`) commits a new `base.txt` on main, runs `factory gate` (a clean merge) and wants a draft naming "code on main".
- State tests for the verdict live in `TestTestsJudge` (`internal/state/state_test.go:507`), with `builtRepo` (`:490`), `testsVerdict` (`:476`), `r.mergeToMain` (`:220`) and `r.out` (`:331`); stale cases at `:522-529` and `:579-584` change code on the branch itself and stay stale under the new rule.
- The ship step says a stale verdict after the gate means "the merge brought code" (`steps/ship.md:36-40`); `skills/sf-ship/SKILL.md` is generated from it.
- Docs that state the old rule: `docs/architecture/logical-view.md:95` (Tests verdict) and `:202` (extension point), `docs/architecture/development-view.md:37` (exports) and `:103` (`factory pr` row), `docs/architecture/scenarios.md:387`, `:390`, `:395` ("compares two trees with `git diff`"), `:420`, `:449` (test name), `:468` ("most passes are stale there"), `docs/design.md:80`, `docs/gotchas.md:15` and `:16`.
- Decisions that state the old rule: D-017 §1 ("a base merge that brings one included, makes it stale"), D-021 Consequences ("A base merge that brings code makes a current tests verdict stale"), D-024 §1 ("A base merge that brings code is named the same way") and §4 ("a base merge that brings code (step 2)").
- The next free decision id is D-040 (`factory next-id D`, 2026-11-11); take it again at build time.

## Stages

Invariants kept (logical view, "Invariants a change must not break"): a verdict enters only as a file on the branch the engine reads; no new state (`verified`/`built` derive as before, by a different currency rule); the engine still writes nothing and grades nothing. Development view: dependencies one way (`tools` calls `state`, not the reverse). Extension point used: logical view "A verdict": "A sha pinned to a commit is current through …" gains the new helper for the tests verdict, `OnlyItemsChangedSince` staying for records.

### Stage 1: the rule (AC-1)

- `internal/state/state.go`: add `func (e *Engine) OwnWorkUnchangedSince(sha, ref string) bool` (exported, named in the development view). It is true when `OnlyItemsChangedSince(sha, ref)` holds (the old rule, a fast path that keeps every current case current); otherwise it takes `mb = git merge-base <e.Adapter.Base> <ref>`, runs `git merge-tree --write-tree --name-only --no-messages <full sha> <mb>`, reads exit 0, or exit 1 with conflicted paths all inside `items_dir`, and is true when `git diff --quiet <tree> <ref> -- . :(exclude)<items_dir>` finds no difference. Any git error, or a conflicted path outside `items_dir`, is false. The sha is checked hex and resolved exactly as now, before git sees it.
- `Engine.tested` calls it instead of `OnlyItemsChangedSince` (`:546`); `testsSection` in `internal/tools/pr.go:323` likewise, and its current text (`:338`) becomes "It covers <h>: the branch changed nothing outside <items_dir> but merging <base>, cleanly, since." (or shorter; the BUG-008 AC-2 test wants "It covers the pushed head (its code at …)", keep that prefix).
- Comments: `OnlyItemsChangedSince` (`:573-580`) now says it is the records' rule (gate, smoke), and the tests verdict's is the new helper; `hasWork`'s (`:680`); `pr.go:146` and `:290-298`.
- Tests: `internal/state/state_test.go` `TestTestsJudge`, new subtest "T-029 AC-1: a passing verdict stays verified across a clean merge of the base": `builtRepo`, a `pass` at the head, the base gains a change to a file the branch changed (other lines) and a new file, pushed, the branch merges `origin/main` → `Verified` with the "passed" note. Also a merge whose only conflict is in `items_dir` stays `Verified`. `cmd/factory/ship_test.go` `TestPR`, subtest "T-029 AC-1: after factory gate merges a base that brought code, pr opens the pull request ready and the verdict covers the pushed head": through the built binary, as the BUG-008 cases do (`shipPRRepo`, code pushed to main, `factory gate`, `factory pr` with the fake `gh`): no `--draft`, the Tests judge section says "It covers the pushed head", no tests-judge line under Not checked; also `factory state T-1` (or the engine) reads `verified` there.
- Rewrite the BUG-008 AC-1 case "a base merge that brings code" (`ship_test.go:999`) to "a commit of the branch's own after a base merge" (main gets code, `factory gate`, then a commit outside items on the branch); want its subject under Not checked. Keep the subtest's "BUG-008 AC-1" prefix (a done item's criterion must stay named).
- Docs, same commit: D-040 written (`docs/decisions/D-040.md`, `accepted` by the owner, see Answers taken); the views and design lines listed in Facts; `steps/ship.md` step 2's sentence: "If it reads `built` and its notes name the tests verdict (stale, or none at the head), the judge has not seen this head's own code: a commit since its verdict, or how a conflict with {{.Base}} was resolved, changed something outside `{{.Items}}`." then `go test ./steps -update`; gotchas `:15`, `:16`.
- Leaves alone: the gate and smoke records' rule, `outcome`, the Not checked commit list (stage 2), the runner and the step's `back`.

### Stage 2: what a stale verdict names, and the records (AC-2, AC-3)

- `internal/tools/pr.go` `testsSection`: when stale, name only the branch's own changes: the non-merge commits `git log --no-merges --format=%h %s --abbrev=7 <sha>..<head> ^<base> -- . :(exclude)<items_dir>`, then each merge commit in `git rev-list --merges <sha>..<head> ^<base>` whose tree outside `items_dir` differs from `git merge-tree --write-tree <parent1> <parent2>`'s (conflicts accepted, as stage 1 reads them), named "<h> <s> (how it resolved the merge)". Still at most 10, then "and N more"; nothing found keeps "the branch changed outside <items_dir>". The base is `e.Adapter.Base`, the full ref.
- Tests, `cmd/factory/ship_test.go` `TestPR`: "T-029 AC-2: a commit of its own or a conflict resolution after the verdict reads stale, and pr drafts naming those and not the base's commits": two cases through the binary. (a) main gets a commit "code on main", the branch merges it with `factory gate`, then commits "own change" outside items → draft, Not checked names "own change", not "code on main" and not the merge. (b) main changes a line the branch changed, the branch merges by hand resolving to a third text, commits → draft, Not checked names the merge commit, not main's commit. Each case also checks `factory state T-1` (or the engine) reads `built` with "the tests verdict is stale". `internal/state/state_test.go` `TestTestsJudge` "T-029 AC-2: …" for the state half of (a) and (b), plus a resolution that takes the branch's side exactly (still stale).
- "T-029 AC-3: the gate and smoke records still go stale on a clean base merge": `shipPRRepo` with a smoke command, `factory gate`, then main gains code and the branch merges it by hand (`git merge --no-edit`, no gate rerun) → pr is a draft, the Gate section says "The record is stale", Not checked has the smoke's stale line, and the `factory/gate` status is `pending` "stale: …"; while the tests verdict in the same repository reads current.
- Docs: `development-view.md:103` and `scenarios.md:420` say what Not checked names; scenario 16's and 17's test lists gain the T-029 tests.
- Leaves alone: `OnlyItemsChangedSince` itself, the gate tool's merge, `outcome`.

## Decisions to record

### D-040 — A tests verdict stays current across a clean merge of the base: it is current while the branch's own change outside items_dir is the one the judge saw

**Context**: D-017 §1 made the tests verdict current while the tree outside `items_dir` is unchanged since its sha, so a base merge that brings code makes it stale; D-021's Consequences and D-024 §1 and §4 carried that into the gate's merge, the ship step and `factory pr`. Since the gate merges the base first (D-021 §2), every ship after the base moved sent the branch back to the judge (T-018, T-019) or opened its pull request as a draft listing the base's own pull requests (T-016's #38), with nothing of the branch's for the judge to read. T-029.

**Decision**:

1. **The rule** (agent's choice in how; the rule is T-029's). A tests verdict at `sha` is current at `ref` when `Engine.OnlyItemsChangedSince(sha, ref)` holds, or when the head's tree outside `items_dir` equals the tree `git merge-tree --write-tree <sha> <merge-base of the base and ref>` writes: the judged commit merged cleanly with the base the branch has merged. It is `state.Engine.OwnWorkUnchangedSince`, used by `Engine.tested` and `factory pr`'s Tests judge section. Comparing the two diffs against their merge bases as text was rejected: a base change in a file the branch also changed shifts the branch's hunks, and a clean merge would read stale.
2. **Conflicts** (agent's choice). A conflict outside `items_dir` in that rebuilt merge makes the verdict stale whatever the resolution, since any resolution changes the branch's own diff; one only inside `items_dir` does not count.
3. **What pr names** (agent's choice). A stale verdict's Not checked line names the branch's own commits outside `items_dir` since the sha (`--no-merges`, not reachable from the base) and the merges whose tree differs from a clean merge of their parents; never the base's commits or a clean merge.
4. **The records keep their rule.** The gate record and the smoke result stay current only while nothing outside `items_dir` changed since their sha (`OnlyItemsChangedSince`), a base merge included: what the branch and the base do together is the gate's to check, after the merge.

**Consequences**: a ship after the base moved no longer costs a judge session or a draft when the merge is clean; the gate after the merge still runs and its record still goes stale on any change. A base change that breaks the branch's criteria without touching its files is caught by the gate's tests, not the judge. The ship step's "the merge brought code" no longer holds. `git merge-tree --write-tree` needs git 2.38 or later.

**Supersedes**: D-017 §1's "a base merge that brings one included, makes it stale" for the tests verdict; D-021's Consequences sentence "A base merge that brings code makes a current tests verdict stale, as merging by hand did"; D-024 §1's "A base merge that brings code is named the same way" and §4's "a base merge that brings code (step 2)", for a clean merge.

## Verification

- `go test -count=1 ./internal/state ./internal/tools ./cmd/factory ./steps ./internal/brief` after each stage; `go test -count=1 -run 'TestTestsJudge|TestPR' ./internal/state ./cmd/factory -v` shows the T-029 subtests.
- `make check` green (lint, test, build, the architecture test naming `OwnWorkUnchangedSince` in the development view, skills in sync after `go test ./steps -update`).
- By hand, stage 1, in a scratch clone: verdict pass, push code to main, `bin/factory gate <ID>` in the worktree, then `bin/factory state <ID>` reads `verified`; one more commit outside items reads `built` with "stale".
- Stage 2: `bin/factory pr <ID> --offline` with `forge: none` in a scratch clone after that commit; `shipped.md`'s Not checked names only that commit.

## For the build session

- `cmd/factory/ship_test.go:999`'s case asserts the old rule and fails as soon as stage 1 lands; rewrite it in stage 1, keeping "BUG-008 AC-1" in the subtest name (`TestDoneItemsCriteriaAreNamedByTests`).
- `pr.go:338`'s "only <items_dir> changed since" is false after a clean merge; the BUG-008 AC-2 test matches "It covers the pushed head (its code at <code>)", keep that prefix.
- `git log <sha>..<head> ^<base>` with a pathspec still lists a clean merge commit (it differs from both parents); use `--no-merges` and check merges one by one with `merge-tree` (checked by hand).
- `merge-tree` exit 1 means conflicts, with the tree still on line 1; `state.git` returns stdout alongside the wrapped `*exec.ExitError`, so test for exit code 1, not `err == nil`.
- Pass the full sha (after `rev-parse`) and `e.Adapter.Base` (the full ref) to git, never the verdict's text, as `OnlyItemsChangedSince` does.
- Stale docs to fix in stage 1 (list in Facts): logical-view `:95`, `:202`; development-view `:37`, `:103`; scenarios `:387`, `:390`, `:395`, `:420`, `:449`, `:468` (D-025 §5's "most passes are stale there" becomes fewer); design.md `:80`; gotchas `:15` (rewrite: a clean base merge keeps it current; a conflict outside `items_dir` or an own commit does not) and `:16` (a base merge that brings code no longer ends the ship at `built`; a conflicted one or a fix does).
- Add to gotchas: comparing two diffs as text cannot tell a clean merge from an own change when both touch one file; the rebuilt merge can.
- Edit `steps/ship.md`, not `skills/sf-ship/SKILL.md`; `go test ./steps -update`.
- Owner question 1 open: if the questions judge passes it to the owner and the owner keeps D-021's rule, nothing is built.

## Read first

- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios.md#16-a-built-item-is-judged-before-ship`
- `docs/architecture/scenarios.md#17-the-ship-steps-known-parts-run-as-tools`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#steps-and-skills`
- `docs/decisions/D-017.md`
- `docs/decisions/D-024.md`
