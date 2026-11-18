---
judge: spec
verdict: fail
sha: 84460d3a64e8d27b232a5fc9e6d7f28999874aa1
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope, third bullet |
| 4 no open call | no | Scope, first bullet, against AC-1 |
| 5 within the vision | yes | |

## Findings

- 4 no open call, Scope first bullet and AC-1: the base is "bare origin and the first commit", but in `cmd/factory` the first commit holds the caller's arguments: `clone(t, files)` (`main_test.go:42`) commits the given work items with the adapter in its only commit, and `newRepo(t, decisions, template)` (`new_test.go:21`) commits an adapter naming `decisions` and an optional `_TEMPLATE.md`; `internal/runner`'s `newRepo(t, branch)` builds its origin on the given branch. So two calls with different arguments cannot share a first commit as the fixtures stand, and the plan must reopen what the base holds; decide it in the item (e.g. "the base is the bare origin and a clone with an empty first commit on `main`; the fixture's own files go in a second commit, pushed by the test" or "one base per distinct argument set, built once"), and draft it as an agent's-choice Note.
- 1 testable from outside, AC-1: "two calls of the package's repository fixture" does not say with which arguments, and with different ones (above) the same-sha outcome either cannot hold or depends on the open call; state it as "two calls with the same arguments" or "two calls with any arguments" to match the decision above, and fix `internal/runner`'s `newRepo` location to `runner_test.go:284` (it reads `:281`, which is the fake's script).
- 3 scope in and out, Scope third bullet: it lists the helpers whose fake settings move (`aroundRepo`, `refusedRunner`, the `FAIL_*` tests, `mergeself_test.go`'s `ARGV` and `Q`, `newPaced`'s `FAKE_*`), but AC-3 fails on every `FAKE_*` set by `t.Setenv` in the package, which also covers `FAKE_MODE` (`file_test.go:54`, `retro_test.go:51`, `models_test.go:83`), `FAKE_DATE` (`retro_test.go:52`), `FAKE_VERDICT` (`spec_test.go:39`), `FAKE_IS_ERROR` (`runner_test.go:154`, `:208`, `tokens_test.go:72`), `FAKE_PUSH` (`runner_test.go:336`) and `FAKE_REFUSALS`/`FAKE_WORK`/`FAKE_RESULT`/`FAKE_STATUS` in `pace_test.go:192-285`; word the bullet as "every `t.Setenv` in `internal/runner`'s tests of a variable only a fake reads (the list in AC-3), including …" so the scope and AC-3 cover the same tests.
