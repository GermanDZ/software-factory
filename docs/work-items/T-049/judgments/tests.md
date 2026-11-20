---
judge: tests
verdict: pass
sha: 8c0c6b30c3a21073a17b56e25ec8144a1a469e02
step_hash: 3a0a46bb10a8
release: v0.1.1-0.20261120193738-af0f4a895945
model: opus
effort: medium
---

## Criteria

`factory evidence T-049` at 8c0c6b3: every row `pass`, every `On base` red (fails): the base's `log --outcomes` prints no merge table, and `internal/outcome` has no `Merge`, `Value`, `IDs` or `SumVerified`.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergetest/merges_test.go:125` (the whole table: every first-parent commit of a 12-commit fixture, ways in order); `:144` (a gate record of another command is not `gate`, a failing smoke is not `smoke`, a `## Verify` whose first line is not its result is not `verify`); `internal/outcome/merges_test.go:29` (`Value`) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 3.550s`; `ok github.com/GermanDZ/software-factory/internal/outcome 0.124s` |
| AC-2 | `cmd/factory/mergetest/merges_test.go:170` (init, `ST-1`, the outage push and the `docs/D-1-judge` merge read `- none`; T-2's merge is gated through its second parent, the single-parent fix naming T-2 is its own head and loses `gate`); `internal/outcome/merges_test.go:10` (`IDs`) | `ok …/mergetest 3.550s`; `ok …/internal/outcome 0.124s` |
| AC-3 | `cmd/factory/mergetest/merges_test.go:208` (the five summary lines, `none: 7 merges, 2 reworked (no-item merges are never counted as reworked)` among them); `internal/outcome/merges_test.go:41` (`SumVerified`: a reworked no-item merge is not counted) | `ok …/mergetest 3.550s`; `ok …/internal/outcome 0.124s` |
| AC-4 | `cmd/factory/mergetest/merges_test.go:219` (`--json` and the global `--json` agree; `merges` match the expected table with `"item": null` and `"verified": []`; `verified_totals` equal the summary lines; `rows`, `totals`, `note` present; a one-commit base prints no `null` array) | `ok …/mergetest 3.550s` |
| smoke | `make smoke` | `smoke: pass`. It was run with this session's `GIT_CONFIG_*` overrides cleared: they set `remote.origin.pushurl` to `nowhere`, which makes the smoke's push to its own temporary origin fail (`fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`). That is this session's environment, not the branch. No `gate.md` is at the head. |

The tests reach the system: the fixture is a real bare origin and clone built with git, each `factory log --outcomes` run goes in-process through `cli.Run`, and every assertion is on the command's output. The expected values (sha7 from `rev-list`, the ways) come from what the fixture committed, not from the code. Also run: `go test -count=1 ./internal/tools ./tools/process` passes (`pr`'s readers now go through `GatePass` and `VerifyPassed` without a change in behaviour; the views name the code and the scenarios cite tests that exist). By hand, `bin/factory --offline log --outcomes` on this repository prints the table and the lines the ship notes give (`none: 120 merges, 38 reworked …`, `gate+tests+smoke: 58 merges, 2 reworked`, `gate+tests: 11 merges, 0 reworked`, `tests: 2 merges, 0 reworked`).

The diff appends: D-125 is a new decision file, with its owner verdict, and no other ref holds a D-125. No accepted decision is edited. The docs the change affects are updated in the code's commits: `scenarios/18.md`, `development-view.md`, `logical-view.md`'s Known limits, `process-view.md`, `gotchas.md` and `cli.go`'s usage comment. The item reads `status: in-progress`, which claims nothing beyond what the tests show.

| Rule | Holds |
|------|-------|
| R-3 | held: `merges_test.go` is in `mergetest`, the package that holds `log --outcomes`; its helpers are `out*` (`outGateRecord`, `outMergeRepo`, `outMerges`), the prefix of the `outcomes_test.go` group; `TestOutcomesMerges` calls `t.Parallel()` first and sets no environment |
| R-4 | held: `cli.go`'s changes print only on `out` and `p.stdout`; the diff adds no `os.Stdout`, `os.Getenv` or `exec.Command` under the paths the rule names (`internal/outcome` is not under them, and it runs only git) |

## Earlier findings

This branch has no earlier tests verdict. The lines below are what the build left under `## Not checked` in `ship-notes.md` (3c29ee8). Since then the only commit is 8c0c6b3, the owner's verdict on D-125, and it changes none of the files these lines name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: the follow-up item "a merge's VERIFIED counts only evidence the merge brought" is not filed (3c29ee8) | left: for the ship or the owner to file; the limit is in D-125's consequences and the logical view |
| Important: `factory retro`'s prompt now holds one merge row per first-parent commit and grows with history (3c29ee8) | left: D-125 §6 and T-026 AC-2 require the prompt to hold the output verbatim; trimming it is a later item |
| Important: D-125's id was taken offline; check that no other branch took D-125 (3c29ee8) | left: no other ref here holds `docs/decisions/D-125.md`; the ship checks again after its fetch |
| Nit: an item's earlier merges count as reworked by fixes on its own build branch before its build merge (3c29ee8) | left: this is AC-3's rule (D-025 §4), stated in D-125's consequences |
| Nit: `tests`, `smoke` and `verify` carry over to later commits, and `smoke` holds from a stale or foreign `gate.md` (3c29ee8) | left: this is what AC-1 states; written in D-125, the logical view's Known limits and gotchas.md |
| Nit: the `none` line's note names only no-item merges, not filing merges (3c29ee8) | left: the note is AC-3's exact text |

## Findings

- no findings
