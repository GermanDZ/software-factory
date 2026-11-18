---
judge: owner
verdict: answered
sha: d4143387a8ba3a3fc4d9bf28a0a37cd0541b83b6
---

## Reasons

- The spec judge failed the item in 3 rounds. Rounds 1 and 2 were fixed by the revisions. Round 3's three findings all come down to one open call: which children `Runner`'s new environment field reaches. None of D-054 §2's five cases holds (no deploy, no data deleted, nothing sent outside the repository, no payment, no safety, privacy or legal exposure), so I made the call as the agent's choice and rewrote the item. Its Notes keep the earlier draft decisions.
- The field reaches the `claude` child only (Scope, second bullet; AC-2). Tools (`childEnv`, `internal/tools/shell.go:27`, `:48`), `shellIn` (`internal/runner/adopt.go:279`), `gh` (`adopt.go:154`) and `git` start as before. AC-2 now checks it from outside: in the same `Step`, a recording override tool does not see the entry. Reason: the item's scope excludes changing what the engine or the tools do. A field that reached the tools or an adopted repository's scripts would change that for a test's sake.
- First finding (`FAKE_DIR`, `FAIL_GATE`, `FAIL_EVIDENCE` are read by the override lines): I took option (a). `tracer` (`around_test.go:44-48`) and the `claim` line (`around_test.go:177`) get the path and the fail-or-not baked in as literals. The third Scope bullet now says which route each variable takes: `FAKE_DIR` takes both, `FAIL_*` the literal only, every other one the field. A new Notes draft decision records this, with option (b) rejected.
- Second finding (`ADOPT_OUT` is read by `scripts/worktree` through `shellIn`): it is also read by the fake `gh` (`adopt_test.go:43`), which runs with the inherited environment. And `adoptRepo`'s tests must stay serial anyway, because `PATH` has to reach the fake `gh`. So `ADOPT_*` and `PATH` keep their `t.Setenv` calls. AC-3 drops `ADOPT_*` and `PATH` from the list of fake settings it forbids, exempts the tests that set them by name, and "Not part of this item" says so. The Notes second bullet is rewritten to record this. It rejects both other routes: letting the field reach `shellIn` and `gh`, which would change the engine, and writing literals into `scripts/worktree` and the fake `gh`, which buys no time.
- Third finding (Scope second bullet and AC-2 must say which children the field reaches): both now name the children it reaches and the ones it does not, matching the two calls above.
- I also fixed the `newRepo` citation in Why from `runner_test.go:281` to `:284`, which round 2 had corrected in AC-1 only.

## Read

- CLAUDE.md
- docs/process.md §3 (in the brief)
- docs/work-items/T-060.md
- docs/work-items/T-060/judgments/spec.md
- internal/runner/around_test.go (lines 15-75, 170-185, 220-310; cited by the findings)
- internal/runner/adopt_test.go (lines 15-75, 255-266; cited)
- internal/runner/adopt.go (lines 148-160, 270-300; cited)
- internal/runner/runner.go (lines 1080-1100; cited)
- internal/tools/shell.go (lines 19-60; cited)
- internal/runner/mergeself_test.go (lines 15-35, 140-165), to check that `ARGV` and `Q` are read only by fake claudes
- grep of `Setenv` and the fakes' variables across internal/runner/*_test.go, to list each variable and its reader
