---
judge: tests
verdict: pass
sha: 6164fbdcf534b4805ca7ef6b21394d70f787bc55
step_hash: 0b668eb10661
release: v0.4.2-0.20261222110321-9c0e1a13f2c9
model: opus
effort: medium
---

## Criteria

Results are from `factory evidence T-147` at 6164fbd; each criterion's test was also run alone with `go test -count=1 -v -run <test>`, and its named subtest printed `--- PASS`. Run alone over a scratch export of `origin/main`, each fails on its own assertion.

| AC | Test (file:line) | Result line | On base | Mutants |
|----|------------------|-------------|---------|---------|
| AC-1 | `steps/testruns_test.go:66` | pass; `ok github.com/GermanDZ/software-factory/steps 0.071s` | red: `the fifth question still runs every test again` | 0/10 |
| AC-2 | `steps/testruns_test.go:76` | pass; same run | red: same assertion on `agents/sf-ac-reviewer.md` | 0/10 |
| AC-3 | `steps/testruns_test.go:87` | pass; same run | red: `the step runs the gate command with no conflict or fix` | 0/10 |
| AC-4 | `tools/process/fastcommand_test.go:12` | pass; `ok github.com/GermanDZ/software-factory/tools/process 0.021s` | red: `commands.fast = "make lint test", want make lint test-fast` | 0/10 |
| smoke | `make smoke` | `smoke: pass` | | |

The tests reach the system: AC-1 and AC-3 render the real embedded steps, AC-2 reads the agent's file, AC-4 loads the repository's adapter with `adapter.Load`.

The mutants' 0/10 is no sign of weak criterion tests: they mutate Go lines, the only non-test Go the branch changes is `internal/runner/runner.go`, and no criterion describes it. Its own test, `TestARedGateResumesAShippedShip` (`internal/runner/redgate_test.go`), passes here (`ok github.com/GermanDZ/software-factory/internal/runner 4.586s`) and fails over the base's code (1 attempt and held, where it wants 2). The runner's tests matching `Held|Ship|Merge|Gate|Hold|Self` pass too (`ok`, 26.797s).

Checks changed: `.claude/factory.yml`, `steps/judge-tests.md` and `tools/process/fastcommand_test.go` are each named by D-251 (accepted), with reasons that hold against the diff. D-004, D-071 and D-105 only gain a superseded-in-part line. The process, development and scenario views, `docs/process.md` and the gotcha follow the change. The item's status is `in-progress`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: no session has run on the new texts yet (ship-notes, Not checked) | left: its reason, a retrospective after the merge, stands |

No earlier tests verdict exists on this branch.

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: the three skills change with their steps, and `TestSkillsInSync` passes |
| R-4 | held: `runner.go` gains a condition only, no print, environment read or child process |
| R-6 | held: the judge step still asks for tables and prose, and adds no bullet to the verdict |

## Findings

- no findings
