---
judge: spec
verdict: fail
sha: 6cab0bd05b1c09b91f67d3c2b26cb1b007a313fe
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1 |
| 5 within the vision | yes | |

The four findings of the previous verdict (the wrapper on `Bin`, AC-4's merge-base baseline, `make smoke` stated apart, stdin in the entry point and Notes) are fixed.

## Findings

- 1 testable from outside, AC-1: "runs, on a fixture repository it builds, `status`, `next`, `brief`, `claim`, `new item` and `gate` both in-process and through the built binary, and gets byte for byte the same stdout" cannot hold for the commands that change the fixture: on one fixture the second `claim` finds the branch already pushed and prints "claimed: … (…)" instead of "claimed T-… on …" (`internal/tools/claim.go:102`, `:184`), and `new item` refuses a file that exists, while on two fixtures the absolute worktree path `claim` prints (`claim.go:184`) and the path `new` prints (`internal/tools/new.go:130`) differ, so the test as written fails, or the builder has to choose how to compare. Smallest rewrite: "runs each command in-process and through the built binary, each run on its own copy of the same fixture at the same path (the in-process run's copy removed before the binary's is made), and gets byte for byte the same stdout, stderr and exit status".
- 4 no open call, AC-1: the same choice (one fixture or a fresh copy per run, and how the copies' paths match) is not recorded in Notes either; the rewrite above records it in the criterion, or add it to Notes as a draft decision (agent's choice).
