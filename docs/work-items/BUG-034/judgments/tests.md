---
judge: tests
verdict: pass
sha: 7b84e83c10e737c4e1971b2390e9241254b5d941
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | cmd/factory/prtest/hooks_test.go:12 (`TestShipToolsRunNoHooks`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 21.262s`; on base: FAIL, assertion (post-checkout, pre-commit, post-commit, pre-merge-commit, post-merge, pre-push, reference-transaction, post-index-change ran) |
| AC-2 | cmd/factory/claimtest/hooks_test.go:13 (`TestClaimRunsNoHooks`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/claimtest 0.730s`; on base: FAIL, assertion (post-checkout, pre-commit, post-commit, pre-push, reference-transaction ran) |
| AC-3 | cmd/factory/sessiontest/hooks_test.go:14 (`TestAdoptRunsNoHooks`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/sessiontest 50.889s`; on base: FAIL, assertion (two post-checkout lines, one per worktree add at adopt.go:89 and :252, plus reference-transaction) |
| smoke | `make smoke` | `smoke: pass` |

`factory evidence BUG-034` refused to run: the worktree holds uncommitted edits (cli.go, overrule.go, merge.go, push.go, runner.go, D-204.md, gotchas.md, the development view, claimtest/hooks_test.go) and an untracked `ship-notes.md`, none of them at the head reviewed. So the `On base` column was taken by hand: HEAD and `origin/main` (f4e0050b) exported with `git archive`, the branch's test files and `factorytest/hooks.go` laid over the base, and the three tests run in each. Every one passes at HEAD and fails on the base on its marker assertion, not on a build error. Each test reaches the built binary on real temp repositories, checks that the command did its work (the gate's merge commit holding the base's later commit, `status: done` committed, `pr create` called; the claim's branch, commit and push; adopt's branch and worktree), and reads the marker files the hooks themselves wrote. The other tests of the five packages pass at HEAD under `go test -count=1`, except `TestDist/the_version_defaults_to_git_describe`, which needs a `.git` the export lacks and passes in the worktree. The smoke ran on the HEAD export too.

The uncommitted edits were not reviewed. Once committed, this verdict is stale. One of them rewrites the body of D-204, which is `accepted`, without a new decision superseding it. The next round should judge that edit against the append-only rule.

## Review rules for this diff

| Rule | Holds |
|------|-------|
| R-3 | held: each new test sits in a command group package (prtest, claimtest, sessiontest), calls `t.Parallel()` first, and the shared `MarkHooks`/`HookMarks` live exported in `cmd/factory/internal/factorytest/hooks.go` |
| R-4 | held: the diff adds no `os.Stdout`, `os.Getenv` or bare `gh` under cli, runner or tools; the changed `exec.Command("git", …)` calls are git, which keeps the process's environment by design (the steer's `os.Environ()` predates the diff) |

## Findings

- Nit: internal/tools/merge.go:204, internal/tools/push.go:58, internal/runner/runner.go:1358: these still pass their own `-c core.hooksPath=/dev/null`, and the helper now adds the same value in front, so git gets it twice; drop the per-call copy.
