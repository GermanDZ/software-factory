---
judge: tests
verdict: pass
sha: 7872edca8ef8e763c2aa30aba5910a3f28d386bf
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/review_test.go:15` `TestTheBuildReviewsItsBranch` (real binary's `factory --json brief T-1 --step build`, step part; and `skills/sf-build/SKILL.md`); On base: red (fails) | `ok  	github.com/GermanDZ/software-factory/cmd/factory	1.449s` (`--- PASS: TestTheBuildReviewsItsBranch`) |
| AC-2 | `internal/brief/brief_test.go:618` `TestTestsJudgeBrief` "T-028 AC-2" (real verified fixture, `Build(e, "T-7", "")`; and `skills/sf-ship/SKILL.md`); On base: red (fails: "still reviews the whole branch either way") | `ok  	github.com/GermanDZ/software-factory/internal/brief	3.148s` (`--- PASS: …/T-028_AC-2…`) |
| smoke | `make smoke` | `smoke: pass` |

Both tests assert on text the rendered step produced (with the base `origin/main`, the items dir and the item id filled by the engine), with order checks (the review paragraph between "Finish every stage" and "Done means"; the verified case before the no-judge case), and both fail on the base with an assertion, not a build error. `go test ./steps` (skills in sync) and `./tools/process` (architecture names) pass. D-039 is new and `proposed`, superseding part of the accepted D-021 §7 without editing it; process.md §5, scenarios 2, 6 and 16, the development view and gotchas are updated; the item's status is `in-progress`. The plan puts each AC in a stage and gives its facts with file:line.

## Findings

- no findings
