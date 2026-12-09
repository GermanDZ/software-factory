---
judge: spec
verdict: pass
sha: 90160c063884afccd630bbb5a63dc0c00cfef1c4
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 are a command's exit, its output, and whether `gate.md` is written, each set up by an untracked or ignored file in a fixture worktree |
| 2 one session's worth | yes | one change to the shared check `dirtyTracked` (`internal/tools/git.go:281`), called by gate (`gate.go:141`), pr (`pr.go:43`) and evidence (`evidence.go:98`) before they run or record anything |
| 3 scope in and out | yes | Scope names the shared helper and its three callers; a clean checkout of the commit is out |
| 4 no open call | yes | Notes draft both calls as the agent's choice: refuse rather than gate a second checkout, and change the shared helper so pr and evidence refuse too (the last verdict's finding) |
| 5 within the vision | yes | the tool's own precondition, as the tracked-files one is (D-001, D-022 §3) |
