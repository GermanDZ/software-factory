---
judge: spec
verdict: fail
sha: 18a72a97398036ec1ddded41ec70e9ce432454bf
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 (already true on the base), AC-2 (an implementation detail and a ship note), AC-3 (no figure) |
| 2 one session's worth | no | AC-2: unbounded, and a chore gets no plan to split it |
| 3 scope in and out | no | Title, Why and Scope describe the tree before T-143, T-144 and T-147 |
| 4 no open call | no | whether the rest is still worth building, and by which measure |
| 5 within the vision | yes | tests and test helpers only; the engine gains nothing |

The item was filed from the review of 2026-12-09. T-144, merged since, names it in its Notes: "When this item lands first, T-123's AC-1 is met and its build should narrow to the rest". The findings ask for that narrowing.

## Findings

- 1 testable from outside, AC-1: it holds on the base, so it proves nothing this item does. `internal/testbin` builds the unstamped binary once per `make test` run, or once per process for a lone `go test` (D-243), and `TestAcceptanceT144SharedBinary` (`tools/process/sharedbin_acceptance_test.go`) and `TestInDirBuildsOnce` (`internal/testbin`) hold it; drop AC-1, take the binary out of the title and Scope, and cite T-144 AC-4 and D-243 as having delivered it.
- 1 testable from outside, AC-2: "the fixture helpers copy a base repository" says how, not what is observed, and "the ship notes give `make test-times`" is a second outcome that only a note holds; rewrite it as one count a test reads, e.g. "with a logging `git` first on `PATH`, a second test asking <named helper> for the same fixture starts no git process; on the base it starts <n>", and move the before and after figures to AC-3's try or to the Notes.
- 1 testable from outside, AC-3: "the figure before the change" names no commit, flags or number, so a person cannot tell what a third under means; write the base commit, three runs each side at the default `TEST_P` and `TEST_PARALLEL` with `TMPDIR` on the scratch volume, the medians compared, and the starting figure (T-144's try read a median of 279.1 s at bddd8349, so a third under is about 186 s).
- 2 one session's worth, AC-2: "the fixture helpers" is unbounded: about 50 files outside `internal/gitfixture` still call `gitfixture.Init`, and `kind: chore` skips the plan (`skip_plan_kinds`, `.claude/factory.yml:6`), so nothing splits the work; name the few helpers it covers, such as `ClaimRepoFiles` (`cmd/factory/internal/factorytest/claim.go`) and `PlugRepo` (`plugin.go`), which run init, clone, add, commit and push on every call, or make it a feature so a plan stages it.
- 3 scope in and out, Why and Scope: several facts are out of date. `commands.fast` is now `make lint test-fast` (T-147, D-251), not the whole suite; `plugBuild` no longer builds per call (D-243); `gitfixture.Copy`, `Built` and `Shared` already build a base once per process and lend its objects (T-060, T-086, T-143, D-245); restate the Why from the tree as it is, and list as in scope only the helpers that still build per call and as out what those items did.
- 4 no open call, Notes: T-144's try found no gain in wall clock from the shared binary and borrowed objects (median 280.0 s before, 279.1 s after), and D-247 says borrowing a test's setup "saves only a few commits", leaving the writing packages to a later item; so whether the remaining setup can give AC-3's third is an open call a build would reopen. Draft it in the Notes with a count of the git starts the named helpers make out of the suite's total, and either set AC-3's target from that count or park the item, saying why.
