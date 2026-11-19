---
judge: spec
verdict: pass
sha: 5f5eca52556cbb2cd856884cc807dba9ab283371
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | yes | |
| 5 within the vision | yes | |

Both findings of the previous verdict are fixed: AC-1 now runs each command on its own copy of the same fixture at the same path, the in-process copy removed before the binary's, and Notes records that choice as a draft decision (agent's choice) with why one shared fixture or copies at different paths cannot give byte-identical output (`internal/tools/claim.go:102`, `:184`, `internal/tools/new.go:130`).

AC-1 to AC-4 are each reached from outside (command output, exit status, a wrapper's call log, `go test -list`, `-v` PASS counts, `git grep`); the binary tests AC-3 names exist today (`cmd/factory/claimtest/version_test.go`, `cmd/factory/help_test.go`, `cmd/factory/sessiontest/pace_test.go`, `factorytest.PlugRun`, `make smoke`). AC-5 is a wall-clock measure on named hardware, marked `[tried]` with how to try it. The entry point, the helpers' switch and the view update fit one build session, or a plan's stages. Scope lists what is out (output changes, `make test`'s command, more git batching, in-process child processes), and nothing touches `docs/vision.md`'s scope.
