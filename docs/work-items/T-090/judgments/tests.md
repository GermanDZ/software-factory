---
judge: tests
verdict: fail
sha: 049da2efb8936c034a84ec407287c91c6a2e7981
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261206112256-123946df34f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/adapter/adapter_test.go:238` (`TestPersonQueue`, Parse of YAML: "", 0, 3, -1, -3); `tools/process/personqueue_test.go:12` (this repository's `.claude/factory.yml` reads 3) | `ok github.com/GermanDZ/software-factory/internal/adapter 0.010s`; `ok github.com/GermanDZ/software-factory/tools/process 0.013s`. On base: does not build (no `PersonQueue` field); the negative-value refusal and the 3 cannot hold on base code. |
| AC-2 | `internal/runner/personqueue_test.go:143` (limit 2: first prompt T-2's, no T-1 prompt, one `T-1 waits: 2 rows wait on a person, limit 2`, ends `no item needs a session`); `:187` (in-flight T-4's tried criterion counts) | `ok github.com/GermanDZ/software-factory/internal/runner 6.149s`. On base: does not build; base `pick` takes T-1 first, so the first-prompt assertion would fail. Fixture checks D-001 `needs-person` and T-3 `try` through a real engine before the run; the fake `claude` records real prompts. |
| AC-3 | `internal/runner/personqueue_test.go:172` (limit 3 and unset: T-1 first, no waits line); `:202` (all ready tried at the limit: both waits lines before `no item needs a session`, `Run` returns nil, no prompt) | same run, pass. On base: does not build; the unset case describes the base's own behaviour ("picks as today"), and the limit-reached case would fail on base (T-1 started). Exit 0 is reached as `Run`'s nil, the plan's choice. |
| AC-4 | `[tried]`: waiting for a try | Not mine to refute; it needs this repository's real queue after the merge, and AC-2/AC-3 reach the behaviour from outside on a fixture, so the mark is right. |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

No earlier tests verdict on this branch. The lines the build left under `## Not checked` in `ship-notes.md` (574b6c6):

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: an item with several `[tried]` criteria started just below the limit can push the queue past it (574b6c6) | left |
| Nit: `runner.Estimates` still schedules a held tried item in the run's order (574b6c6) | left |
| Nit: at `--max`, `endAtMax` prints no waits line of its own (574b6c6) | left |
| Nit: with `judges:` without `owner`, a `needs-owner` row does not count (574b6c6) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: the runner prints the waits line through `r.logf`; no `os.Stdout`, `os.Getenv` or `exec.Command` added |
| R-5 | not held: `person_queue` has its logical-view row, a default (0) and a Parse refusal, but no commented line in `examples/kaze.factory.yml`, `examples/studiolo.factory.yml` or `steps/inception.md` (finding below) |

## Checks changed

`.claude/factory.yml` is named by D-164 §8, which the branch adds; its reasons (this repository's cap of 3) hold. `tools/process/personqueue_test.go` is under the `tools/process/` entry and no decision on the branch names it (finding below). The added test only reads the adapter file and weakens no check.

## Findings

- Important: internal/adapter/adapter.go:102: R-5 does not hold: the new adapter field `person_queue` has no commented line in `examples/kaze.factory.yml`, `examples/studiolo.factory.yml` or `steps/inception.md` (beside their `# budget:` lines), so an adopting repository never learns of it; add `# person_queue: 3   # factory run starts no ready item with an AC-n [tried] criterion while this many try or needs-person rows wait (T-090, D-164); unset or 0: no limit` to each, then `go test ./steps -update`.
- Important: tools/process/personqueue_test.go:1: a change to a `checks:` path (`tools/process/`) that no decision on the branch names (D-164 names only `.claude/factory.yml`); since D-164 is accepted and must not be edited, add a proposed decision (or name it in a new one) saying the branch adds `tools/process/personqueue_test.go`, a test that reads this repository's adapter for AC-1 and weakens no check.
