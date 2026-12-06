---
judge: tests
verdict: pass
sha: aec439ca5579725b70c0195d70046c8d247534ea
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261206112256-123946df34f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/adapter/adapter_test.go:238` TestPersonQueue "T-090 AC-1: person_queue: 3 reads a limit of 3; …" (`adapter.Parse` on YAML: absent, 0, 3, two negatives refused by name); `tools/process/personqueue_test.go:12` "T-090 AC-1: this repository's adapter sets person_queue: 3" (`adapter.Load` of the real `.claude/factory.yml`) | `ok internal/adapter 0.012s`, `ok tools/process 64.951s`; On base: red (does not build). The assertions would fail too: the base has no `PersonQueue` and refuses no negative value |
| AC-2 | `internal/runner/personqueue_test.go:143` "T-090 AC-2: with person_queue 2 and two rows waiting …" and `:187` "T-090 AC-2: a tried item in flight counts toward the queue …" | PASS (1.95s, 3.89s), `ok internal/runner 100.678s`. Real `Runner.Run` over a fixture origin whose base holds a needs-person D-001 and a done T-3 with an open `[tried]` AC-2, checked in setup through the engine; the fake `claude` logs each prompt; asserts T-2's prompt first, none for T-1, exactly one `T-1 waits: 2 rows wait on a person, limit 2`. On base: red (does not build); its pick would start T-1 first, so the assertion would fail |
| AC-3 | `internal/runner/personqueue_test.go:172` "T-090 AC-3: with person_queue 3/unset, the run starts T-1's session first and prints no waits line" and `:202` "T-090 AC-3: with the limit reached and every ready item tried, …" | PASS (2.96s, 2.93s, 0.67s). The below-limit cases describe the base's behaviour ("picks as today"), as the criterion says; the limit-reached case asserts `Run` returns nil with no result and no prompt file, and both waits lines before `no item needs a session`, which the base (it would start T-1) fails |
| AC-4 | none: `[tried]` | waiting for a try. The mark holds: it is this repository's live queue after the merge, a real `factory run` spending sessions; the setting is checked by `tools/process/personqueue_test.go` and the behaviour by AC-2's fixture |
| smoke | `make smoke` | `smoke: pass` |

Also run: `go test -count=1 ./internal/adapter ./internal/runner ./internal/state ./tools/process ./steps`, all ok (the architecture and scenarios tests in `tools/process` included; `TestMergeSelf` and the `--max` tests in `internal/runner` follow the new `pick`).

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| R-5: `person_queue` has no commented line in `examples/kaze.factory.yml`, `examples/studiolo.factory.yml` or `steps/inception.md` (049da2e) | fixed in 2efad59: a `# person_queue: 3 …` line beside `# budget:` in all three, and `skills/sf-inception/SKILL.md` regenerated (`./steps` ok) |
| `tools/process/personqueue_test.go` changes a `checks:` path no decision names (049da2e) | fixed in 2efad59: D-165 names the file, says it adds a check and loosens none; accepted by the owner judge in aec439c |
| Nit: an item with several `[tried]` criteria started below the limit can overshoot it (ship-notes) | left |
| Nit: `runner.Estimates` still schedules a held tried item in the run's order (ship-notes) | left |
| Nit: at `--max` with every remaining item held, `endAtMax` prints no waits line of its own (ship-notes) | left |
| Nit: with `judges:` without `owner`, a `needs-owner` row waits on a person yet does not count (ship-notes) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/inception.md` and `skills/sf-inception/SKILL.md` change together, and `go test ./steps` passes (no drift) |
| R-4 | held: the runner's new output goes through `r.logf`; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added under `internal/runner` |
| R-5 | held: `person_queue` row in `docs/architecture/logical-view.md:192`, commented lines in both examples and `steps/inception.md`, default 0 (no limit) needs no `defaults()` entry; not a path field |

## Checks changed

`.claude/factory.yml` (+4) is named by D-164 §8; `tools/process/personqueue_test.go` (+21) by D-165. Both add, neither loosens a check.

## Findings

- no findings
