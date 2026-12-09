---
judge: spec
verdict: pass
sha: 748bc3def7eef14a384cc18cef3b9cda092b0dc8
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2, AC-3: a second `factory run`'s output and the sessions it starts, on a fixture repository with a run log, a branch moved or not, and the item file on the base edited or not |
| 2 one session's worth | yes | one new `Entry` field and one read of the run log where `Run` builds its skip set |
| 3 scope in and out | yes | Scope: in, the skip across runs, with or without a branch; out, the number of retries; `factory step` still runs the item |
| 4 no open call | yes | Notes: branch tip decides, not the base's; no branch, the item file's blob on the base stands in; a stuck line with no tip does not skip. The previous verdict's three findings are taken. The retry loop the Why cites is now at `internal/runner/runner.go:400`, not `:386`, a pointer the build can follow, not a call |
| 5 within the vision | yes | pacing within `factory run`, M2; it adds no check or gate and `factory step` overrides it (D-001) |
