---
judge: tests
verdict: pass
sha: b1cdcf31a73bf987434bd667326f9e1d2307a796
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/earlier_test.go:31`, `:79`, `:90` (`TestTheTestsJudgeReadsTheEarlierRounds`, three "T-054 AC-1" subtests, through the binary on a real clone) | `--- PASS: TestTheTestsJudgeReadsTheEarlierRounds (2.67s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 6.703s`; On base: red (fails) |
| AC-2 | `internal/brief/chained_test.go:40` (`brief.Build` on a real git fixture, and `skills/sf-ship/SKILL.md`) | `--- PASS: TestTheShipChainsTheReviews (1.79s)`; `ok github.com/GermanDZ/software-factory/internal/brief 5.962s`; On base: red (fails) |
| AC-3 | `internal/brief/chained_test.go:54` | same run as AC-2; On base: red (fails) |
| AC-4 | `internal/brief/chained_test.go:64` | same run as AC-2; On base: red (fails) |
| AC-5 | `cmd/factory/severity_test.go:45` (rendered briefs through the binary, and `agents/sf-ac-reviewer.md`) | `--- PASS: TestFindingsCarryASeverity (1.95s)`; On base: red (fails) |
| AC-6 | `cmd/factory/severity_test.go:85` (`factory state` on a real clone with an old-format fail and a pass with a Nit line) | same run as AC-5; On base: red (fails), from the "read as `Important`" sentence; its routing half is the base behaviour the criterion keeps. Manual half: `diff` of `factory status --all --offline` (state and next columns) from the base's binary and the branch's on this repository: identical, exit 0 |
| smoke | `make smoke` | `smoke: pass` (T-1 ready → sf-judge-spec, next T-1, brief names sf-judge-spec) |
| gate | `make check` | lint, every package `ok`, build: green |

Each assertion reads text the engine rendered from the steps and from the branch's git history (verdict versions, `ship-notes.md`, shas the fixture committed), not a value handed back by the test. Deleting the `earlier` part or the step sentences turns them red, as the On base column shows. `factory --json brief T-054 --step judge-tests` lists `head, earlier, step, …`, and the parts add up to the brief's 104546 bytes. The decision log is appended to: D-079 is new, accepted by the owner judge's verdict, and edits no other decision. The logical, development and process views, design.md, process.md, gotchas.md and scenario T-054 name the new part, `Engine.Earlier` and `tools.NotChecked`. The item stays `in-progress`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: internal/brief/earlier.go: Not checked lines shown without the round that left them (build, ship-notes.md) | left, with a reason; no commit since changed it, and it changes no criterion's outcome |
| Nit: the three test files each cut the `earlier` part with their own loop (build, ship-notes.md) | left, with a reason; test-only |
| Nit: internal/brief/brief.go: the ship's brief walks the verdict history even with no tests judge (build, ship-notes.md) | left, with a reason; bounded to the branch's own commits since the base |

No earlier tests verdict is in the branch's history.

## Findings

- no findings
