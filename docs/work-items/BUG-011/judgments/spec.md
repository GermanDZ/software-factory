---
judge: spec
verdict: fail
sha: 1a65e5d8e17e7543cd61a76f4f827b6bcee9a662
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | |
| 2 one session's worth | yes | |
| 3 scope in and out | no | AC-1; Scope "Changes"; Notes, third draft decision |
| 4 no open call | yes | |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, AC-1 and Scope "Changes": both say the item covers a branch `done` with "no pull request is open for the branch" / "no open pull request", which literally includes a pull request closed unmerged; but "Not changed" and the third Notes draft decision keep that case reading done as today, and `internal/state/state.go` does read it done (the closed PR clears the claim at the `pr != nil && !open` branch, and the branch's `status: done` is still overlaid into `e.Items`, so `case it.Status == "done" && !open` returns Done). A test written from AC-1 with a closed pull request expects not done; a build that follows the Note fails that test. Smallest rewrite: in AC-1 replace "no pull request is open for the branch" with "the forge has no pull request for the branch, open or closed", and in Scope "Changes" replace "which has no open pull request" with "for whose branch no pull request was ever opened".
