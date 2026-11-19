---
judge: spec
verdict: fail
sha: 94e5377ab5d1061987453caad3866dc5fd31786c
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | AC-3 against Scope's "Not part of this item" |
| 4 no open call | yes | |
| 5 within the vision | yes | |

AC-1 and AC-2 check out against the code: the six packages that isolate today, `internal/state` and `internal/runner` having no isolation, `TestFixturesCopyOneBase` in both, and `gitfixture.go:135` covering only the base are all as the item says. AC-4's `[tried]` mark holds, because it times the whole of `make test` on an 8-core Mac, and a test inside `make test` cannot time that run. AC-1 already reaches the no-maintenance outcome in miniature.

## Findings

- 1 testable from outside / 3 scope, AC-3: the second clause, "no `.go` file outside the helper and its own tests sets `GIT_CONFIG_GLOBAL` or `GIT_CONFIG_NOSYSTEM` itself", cannot pass with the item as scoped. `internal/gitfixture/gitfixture_test.go:50` (`t.Setenv("GIT_CONFIG_GLOBAL", cfg)`) is outside the helper, and Scope's "Not part of this item" says it stays. AC-2's own test also has to set `GIT_CONFIG_GLOBAL` to the hostile file for the `go test` it starts. Smallest rewrite: name the exceptions in AC-3, for example "no `.go` file outside the helper and its own tests sets `GIT_CONFIG_GLOBAL` or `GIT_CONFIG_NOSYSTEM` itself, except `internal/gitfixture/gitfixture_test.go` and the test named `T-068 AC-2`, which set a hostile global config on purpose". Another option is to narrow the clause to what the item removes: "no `TestMain` and no per-command environment outside the helper points `GIT_CONFIG_GLOBAL` at an empty file or `/dev/null`".
