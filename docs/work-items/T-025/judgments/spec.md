---
judge: spec
verdict: pass
sha: 042379ad8ebae5476b2441f25cba8eda6cfff758
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 names the fetched tip, what stays as it was (branches, HEAD and files, `git worktree list`; remote-tracking refs move only by the fetch), the output and exits 0/1; AC-2 is a `gh api` post a fake `gh` records, as T-022's tests do for `factory pr` (`github.postStatus`, forge.go); AC-3 bounds the walk by a printed N and states the output when a green tip is found within N and when none is |
| 2 one session's worth | yes | a gate in a scratch tree (`scratchTree`, onbase.go, with `factory gate`'s fetch, gate.go), the status post (`postStatus`, forge.go) and one bounded first-parent walk; a plan can split the walk into a second stage |
| 3 scope in and out | yes | Scope now covers the smoke (printed after the gate; status and exit follow the gate command alone) and lists what is out: schedule or hook, filing the bug, reverting, any item's state |
| 4 no open call | yes | the status read is drafted in Notes for the build's decision (a tool may read statuses for its own report; D-022 §2 stands for state); N and the flag's name are left to the plan by name. The Scope's "the flag's name is the plan's call" sits beside AC-1's `--base`: a plan that picks another name rewrites AC-1 in the same commit, which is the plan's to record |
| 5 within the vision | yes | a tool that reports (D-019 §4, D-029 §3); no schedule or trigger in the engine (D-019 §1); no state derived from it (D-001, D-022 §2) |

## Findings

None. The four findings of the previous verdict (sha 5e08793) are each addressed in the item as it stands.
