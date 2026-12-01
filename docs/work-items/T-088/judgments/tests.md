---
judge: tests
verdict: pass
sha: e8db480a7b938070ac357fc2a7d6c4eec8dad688
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261130195052-2fda2f79fb7a
model: opus
effort: medium
---

## Criteria

`factory evidence T-088` at e8db480 (`go test -count=1 {packages}`), every tested row `pass` at the head and red on the base (8a0250e with the branch's tests over it).

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/tools/sweep_test.go:137`, `:161` (`TestSweep`, through `tools.Run` on a real bare origin, clone and two worktrees; asserts the exact `swept` line, refs gone locally and on the origin, the directory gone, T-2 untouched) | pass; on base red (does not build: `sweep` is not a tool there, and the assertions read refs and directories git leaves, so they would fail too) |
| AC-2 | `internal/tools/sweep_test.go:200`, `:209`, `:220`, `:234`, `:246` (untracked file, local filing commit, origin-only commit from another clone, the checkout factory runs in, second sweep) | pass; on base red (does not build) |
| AC-3 | `internal/runner/sweep_test.go:62`, `:90`, `:109`, `:127` (`Runner.Run` on the `newPaced` fixture: one line for a run with nothing ready, recording `origin/main` after another clone's push to prove the sweep follows the fetch; three lines for two steps then none; main worktree from a linked one; lines printed once per run) | pass; on base red (fails) |
| AC-4 | `internal/runner/sweep_test.go:138` (exit 3: one `sweep: failed (exit 3): boom`, one `sweep` `stuck` run-log entry, same steps, items and sessions as a control run with no sweep, which prints and logs no sweep); `tools/process/sweep_test.go:12` (reads `.claude/factory.yml`, `commands.sweep` is `bin/factory sweep`) | pass; on base red (fails: base's adapter has no `sweep`) |
| AC-5 | `[tried]`: none; a run against this repository's own origin after the merge, which no test fixture can stand in for | waiting for a try |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: tools/process/sweep_test.go:1: a `checks:` path no decision on the branch names (e8689cb) | fixed in 8b4b348: D-159's Consequences names `tools/process/sweep_test.go` as AC-4's adapter check, adding a check and weakening none; the owner judge judged it again (e8db480) |
| Nit: the race between the ancestor check and the origin push is not reached from outside; `TestSweepDeleteArgs` checks the lease (ship-notes) | left: `internal/tools/sweep.go` unchanged since e8689cb |
| Nit: gitignored files in a clean done worktree are removed with it (ship-notes) | left: `internal/tools/sweep.go` unchanged since e8689cb |

## Checks changed

`.claude/factory.yml` (+3) adds `sweep: bin/factory sweep`; D-159 §2 names it. `tools/process/sweep_test.go` (+21) adds AC-4's adapter check; D-159's Consequences names it. Both add, neither weakens a check.

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: `internal/runner/sweep.go` runs the command with `tools.ShellIn(r.Environ, …)` and prints through `r.logf`; `internal/tools/sweep.go` prints on `env.Stdout`/`env.Stderr` and starts only git through `git()`; no `os.Stdout`, `os.Getenv` or `exec.Command` in either |

## Other checks

D-159 is a new file (no decision log edited); the process, logical and development views and scenario T-088 name `Runner.sweep` and `factory sweep`, and `factory sweep`'s usage is in `Usages`. The item's `status` is `in-progress` and claims nothing beyond the tests.

## Findings

- Nit: internal/tools/sweep.go:113: `sweepRefs` ranges over the `tips` map, so when two of an item's refs are unmerged the `kept T-1: branch not merged (<ref>)` line names either one from run to run, and a run prints it twice under different text (the runner dedupes by line); sort `out` by part order then ref name before returning.
