---
judge: spec
verdict: fail
sha: 6926bfe7f19f63d7c0b0d396c900a2825ae71cfc
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | Scope |
| 4 no open call | no | Notes, draft decision |
| 5 within the vision | yes | |

## Findings

- 4 no open call, Notes (draft decision): the refspec it names first, `+refs/heads/*/<ID>-*:refs/remotes/<remote>/*/<ID>-*`, has two wildcards, which git refuses (`git check-ref-format --refspec-pattern 'refs/heads/*/T-107-*'` exits 1; a refspec pattern takes one `*`), so the build would have to reopen the call between it and "the equivalent per-branch listing from `git ls-remote`", and the reason given against `ls-remote` alone no longer separates the options; rewrite the draft to name one mechanism git accepts, e.g. "claim's fetch adds one refspec per branch type, `+refs/heads/<type>/<ID>-*:refs/remotes/<remote>/<type>/<ID>-*` for feat, fix, chore and docs (process.md §3), to the fetch it already runs; it does not use `git ls-remote` and does not widen `remote.<name>.fetch`", or, if branch types beyond those four must be seen, "lists `git ls-remote <remote> 'refs/heads/*'`, keeps the refs whose last segment starts `<ID>-`, and fetches each as `+refs/heads/<b>:refs/remotes/<remote>/<b>`".
