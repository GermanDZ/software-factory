---
judge: spec
verdict: fail
sha: a1f71e7338903da74036db2139c4fa35ed74f897
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope (the runner's helper) |
| 4 no open call | yes | Notes draft decision |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-1 and AC-2: the hook directory names only `pre-commit`, `post-commit`, `pre-merge-commit` and `pre-push`, so a fix that adds `--no-verify` to each commit, merge and push passes both criteria while the hooks the Why is about still run with the operator's credentials: the gate's merge of the base (`internal/tools/gate.go:159`) runs `post-merge` even on a fast-forward, `claim`'s `git worktree add` runs `post-checkout`, and every commit runs `prepare-commit-msg` and `commit-msg`, none of which `--no-verify` stops for all of them; rewrite the hook list in AC-1 as "a directory where every hook git runs (at least `pre-commit`, `prepare-commit-msg`, `commit-msg`, `post-commit`, `pre-merge-commit`, `post-merge`, `post-checkout`, `pre-push`, `reference-transaction`) writes a marker file", and have AC-1's gate run on a branch whose base has moved, so its merge of the base happens.
- 3 scope in and out, Scope: it puts "the runner's" git helper in scope (`gitOut`, `internal/runner/runner.go:2080`, whose `worktree add` in `internal/runner/adopt.go:89` and `:252` runs `post-checkout`), but no criterion reaches a command the runner starts; add "AC-3 `factory adopt` (or the runner's step that makes a worktree) in that repository leaves no marker", or move the runner's helper to Not in scope with the reason.
- 1 testable from outside, Why: the cited lines have moved (`internal/tools/merge.go:179` is now `:204`, `internal/runner/runner.go:1032` is now `:1358`); update them when rewriting, so the build reads the right places.
