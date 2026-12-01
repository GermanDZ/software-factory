---
judge: tests
verdict: fail
sha: e8689cbd7f69cffda0cb6ffb1a425efc98447c00
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261130195052-2fda2f79fb7a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/tools/sweep_test.go:137` (`TestSweep`, "T-088 AC-1: a done item merged into the base loses its worktree and its four branches, …"), `:161` ("T-088 AC-1: parts already gone are not named"): a real bare origin and clone, `tools.Run` as `factory sweep` calls it; asserts the exact `swept T-1: …` line, the refs gone locally and on the origin, the worktree gone, T-2 untouched. On base: red (does not build), since `sweep` does not exist there. | `ok github.com/GermanDZ/software-factory/internal/tools 2.102s` |
| AC-2 | `internal/tools/sweep_test.go:200`, `:209`, `:220`, `:234`, `:246` (uncommitted change, unmerged local filing branch, unmerged origin branch, the checkout factory runs in, a second sweep prints nothing): each asserts one `kept T-1: <reason>` line, nil error and all five parts left. On base: red (does not build). | `ok github.com/GermanDZ/software-factory/internal/tools 2.102s` |
| AC-3 | `internal/runner/sweep_test.go:62` (`TestRunSweeps`, nothing ready: one sweep, which sees a commit pushed before `Run`, so after the fetch; `no item needs a session`), `:90` (from a linked worktree the sweep runs in the main worktree), `:109` (two steps, then nothing: three sweeps), `:127` (a line printed once per run), through `Runner.Run`. On base: red (fails). The order before the inbox is read from the code (`internal/runner/runner.go:691`, before the `InboxOff` block), not asserted. | `ok github.com/GermanDZ/software-factory/internal/runner 5.775s` |
| AC-4 | `internal/runner/sweep_test.go:138` (`exit 3` prints `sweep: failed (exit 3): boom` once, one `sweep` `stuck` entry, the same steps and sessions as a control run with no sweep, which prints and logs no sweep), `tools/process/sweep_test.go:12` (`TestAdapterSweeps` reads `.claude/factory.yml`: `commands.sweep` is `bin/factory sweep`). On base: red (fails). | `ok github.com/GermanDZ/software-factory/internal/runner 5.775s`; `ok github.com/GermanDZ/software-factory/tools/process 0.144s` |
| AC-5 | `[tried]`, waiting for a try: it needs this repository's own origin and worktrees after the merge, which no fixture holds; the mark stands. | waiting for a try |
| smoke | `make smoke` in the worktree | `smoke: pass` |

## Earlier findings

No earlier tests verdict on this branch. The build's ship notes left two lines under Not checked; no commit after them changed what they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: the race between the sweep's ancestor check and its origin push is not reached from outside; `TestSweepDeleteArgs` checks the lease (01cbf28) | left |
| Nit: gitignored files in a done item's worktree are removed with it (01cbf28) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: `internal/tools/sweep.go` prints on `env.Stdout` and `env.Stderr` and runs only `git` through `git()`; `internal/runner/sweep.go` runs the command with `tools.ShellIn(r.Environ, …)` and prints through `r.logf`; no `os.Stdout`, `os.Getenv` or `exec.Command("gh", …)` |

## Findings

- Important: tools/process/sweep_test.go:1: this file is under `tools/process/`, a path the adapter's `checks:` names, and no decision on the branch names it. D-159 names `.claude/factory.yml` only, and `docs/decisions/judgments/D-159.md` is a verdict, not a decision. The new test only adds a check and weakens none, but its reason is written nowhere. Smallest fix: add a sentence to a decision the branch adds (D-159's Consequences, which the owner judge then reads again, or a new proposed decision) naming `tools/process/sweep_test.go` and saying it adds AC-4's adapter check.
