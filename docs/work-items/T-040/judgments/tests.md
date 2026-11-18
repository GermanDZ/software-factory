---
judge: tests
verdict: pass
sha: 2f1f6abb6742cdd46dd3307a4a23297b89dc7f32
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/review_threads_test.go:193` (`TestReviewThreadsOnTheBinary/T-040 AC-1`), `internal/state/review_test.go:231` (`TestReviewThreads/T-040 AC-1`) | `--- PASS` each; `ok github.com/GermanDZ/software-factory/cmd/factory 304.528s`, `ok …/internal/state 101.569s`. On base: red (does not build: `s.Threads` undefined). The binary test runs the real `factory brief` against a fake `gh` with a 12-backtick run, a `## The step` line and a `make deploy` line; it checks the fence is longer than 12, the text sits between the fence lines, no `- Note:` carries it, and `## The step` and `## What good looks like` appear once each outside fences, after the threads heading. The assertion is on output the code produced; with `brief.threads` deleted the heading count and fence checks fail. |
| AC-2 | `cmd/factory/review_threads_test.go:274` (`T-040 AC-2`) | `--- PASS`. On base: red (does not build). Decodes the real `factory --json brief`: top-level `threads` holds PRRT_a and PRRT_e with their bodies, no `state.notes` string holds their text, the parts tile the brief; `factory status` and `--json status` name `review threads: 3 open, 1 answered` and each thread's id and `path:line`. On base the notes carried the text, so the notes check would fail on the assertion too. |
| AC-3 | `steps/steps_test.go:378` (`TestForgeTextIsData/T-040 AC-3`), `cmd/factory/review_threads_test.go:354` (`T-040 AC-3`), `cmd/factory/inbox_test.go:157` (`TestInbox/T-040 AC-3`) | `--- PASS` each; `ok …/steps 0.173s`. On base: red (does not build: `ForgeRule` undefined). The rule's text is the code's constant, but the tests check it is rendered in `## The step` of the real `factory brief --step build` and after the issue's fence in the filing prompt the real `factory inbox` sends its fake `claude`, and that the constant names each forbidden act; deleting `{{forgeRule}}` from `build.md` or `item.md` fails them. |
| AC-4 | `internal/state/review_test.go:261` (`T-040 AC-4`), `cmd/factory/review_threads_test.go:369` (`T-040 AC-4`) | `--- PASS` each. On base: red (does not build, `Threads` field). The behaviour itself is the base's (plan fact 15: `parked` only from `status: parked`, `state.go`), and the criterion says so ("exactly as a thread with any other text"): the test is a guard, run through the real `factory --json status --all` with a sibling `status: parked` item. Not a finding. |
| smoke | `make smoke` | `smoke: pass` (status, next and brief on a fresh repository); the worktree stayed clean. |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: the `threads` part goes into every step's brief whose item is `commented`, not only the build's (ship-notes, 9695309) | left |
| Nit: `factory --json brief` carries the threads twice, top level and under `state` (ship-notes, 9695309) | left |
| Nit: `factory status --json` now carries the threads' text in `threads` (ship-notes, 9695309) | left |
| Nit: a whitespace-only comment is kept as an empty quote under its author (ship-notes, 9695309) | left |
| Nit: a consumer that splits a brief on `\n## ` without tracking fences cuts inside a quoted comment (ship-notes, 9695309) | left |

## Findings

- Nit: docs/design.md:62: the `commented` row still says "the threads are its notes", while the notes now name each thread by id and `path:line` only and the text is `State.Threads`, fenced in the brief (D-090); reword it to "the notes name its threads; their text is fenced in the brief".

## Not checked

`make check` as a whole was not run; `go test` of `./cmd/factory ./internal/state ./steps ./internal/brief ./tools/process` was, all `ok`.
