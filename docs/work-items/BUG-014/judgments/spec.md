---
judge: spec
verdict: pass
sha: e8d555c45ae9edb3d54223733e5cfb06ad6216e1
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 each name the three flags, the exit code, stdout, and the fake plugin's empty record or the absent item table |
| 2 one session's worth | yes | one early help check per command in `cmd/factory/main.go`, tests on the existing fake plugin |
| 3 scope in and out | yes | Scope covers every command in `commands` (`main.go:55`) but `version`, which "Not in scope" names; AC-1 to AC-3 together list all thirteen |
| 4 no open call | yes | exit code, stdout, and exact-match help flags are drafted as agent's choices in Notes |
| 5 within the vision | yes | a CLI fix inside M1's engine |

## Findings

None. Both findings of the earlier verdict are resolved: AC-1 to AC-3 now test `-h`, `-help` and `--help` each, and `version` is named out of scope.
