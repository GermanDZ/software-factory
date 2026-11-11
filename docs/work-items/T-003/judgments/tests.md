---
judge: tests
verdict: fail
sha: 399e7c1dcb3f9a9dd904b4333ba119e97ce32537
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `steps/steps_test.go:43` `TestSkillsInSync` "T-003 AC-1: …": renders `item`'s `SkillFile`, compares it to `skills/sf-item/SKILL.md`, and checks that the same `checkSkill` fails on a copy one byte off and on a missing file. On base: red (fails) | `ok  	github.com/GermanDZ/software-factory/steps	0.250s` |
| AC-2 | `steps/steps_test.go:96` `TestTheItemStepTakesAFreeID` "T-003 AC-2: …": renders the real step with `next_id` named, with the brief's "names none" text and with `SkillCtx`. On base: red (fails) | `ok  	github.com/GermanDZ/software-factory/steps	0.250s` |
| AC-3 | `internal/runner/file_test.go:88` `TestFileReadsANewItem` "T-003 AC-3: …": a real clone and a fake `claude`, covering the named pushed branch, the base, a local branch, a misnamed branch and no item. `cmd/factory/file_test.go:42` `TestFileCommand` "T-003 AC-3: …": the real binary prints `T-2`, then `status --all` reads it. On base: red (fails) | `ok  	github.com/GermanDZ/software-factory/internal/runner	15.733s`; `--- PASS: TestFileCommand (4.27s)` / `ok  	github.com/GermanDZ/software-factory/cmd/factory	13.216s` |

Every criterion's test is red on the base, and each asserts output the code produced. D-035 is a new `proposed` file, and no accepted decision changed. The item's `status` is still `in-progress`. The only change since the last verdict (9619648) is 58ff08b, a `git fetch` before `runner.File` takes its snapshot of known ids. Both findings come from that commit.

## Findings

- internal/runner/runner.go:411: no test covers the fetch that 58ff08b adds before the known-ids snapshot. Every fixture (`bugRepo`, `plugRepo`) leaves nothing on origin that the clone hasn't fetched, so deleting lines 411-415 keeps every AC-3 test green, and the "succeeds only when … a new item" guard against an id another clone pushed earlier is unproven. Smallest fix: a subtest of `TestFileReadsANewItem` that, before `r.File`, pushes `T-3.md` to origin from a second clone and has the fake file nothing, then asserts the run is stuck with "no new item", not advanced on T-3.
- docs/architecture/process-view.md:109: the Filing section says `runner.File` "builds the engine, notes every id it reads", but since 58ff08b it fetches before that snapshot, and the runtime table at :13 shows only the fetch after the session. Smallest fix: say it fetches first, in both places (and in scenarios.md:480-483 if that scenario lists the steps).
