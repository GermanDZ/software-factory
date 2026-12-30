---
judge: tests
verdict: pass
sha: b6603e3a657507be750f0fe0dcc7c75e5f8cdf0b
step_hash: 5def8a236b95
release: v0.4.2-0.20261230191958-b92d0e8db9ca
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | tools/replay/checks_acceptance_test.go:529 | pass; on base red (does not build). Runs the Makefile's bench line with a fake claude on a fixture source and reads report.json and the table. The base's report has no criteria, so the assertion itself would fail |
| AC-2 | tools/replay/checks_acceptance_test.go:647 | pass; on base red (does not build). Runs the built tool with -try on sets of pins with a fault at a time, and checks that no session starts. The base has no -try flag |
| AC-3 | tools/replay/checks_acceptance_test.go:797 | pass; on base red (does not build). Fixture pins through Checker.Check, the 36 real criteria read at the merges' first parents, and make check's own TestReplayCasesPinned on pins with a check and a drop taken away |
| AC-4 | tools/replay/checks_acceptance_test.go:973 | pass; on base red (does not build). Both builds add the check's helper name to the base's stop_test.go: the right one scores, the wrong one reads fail, not build |
| AC-5 | tools/replay/realcases/realcases_test.go:39 | pass; on base red (fails, by assertion: no -try flag). Runs the built tool over the ten real cases and holds the summed counts to benchmarks/README.md |
| smoke | make smoke | smoke: pass |
| neighbour | go test -count=1 ./tools/process | ok, 159 s |

The results are from factory evidence T-148 at b6603e3, run with the base's adapter less its mutants command (4 min 18 s), so there is no Mutants column: with that command a run is estimated at 45 minutes, past one command's limit of 600 s. No mutant was run in this round. Since the last round only documents changed; it read the ten mutant patches, without running them to a result.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: AC-5 marked [tried] though a test can reach it (ad4b705) | fixed in 5efd9ca, 62a3ed0 and 7f48a62 |
| Nit: T-076's check of AC-5 searched the whole brief (ad4b705) | fixed in 5efd9ca and 62a3ed0, as round 2 found; no check changed since |
| Nit: T-048 AC-2 and T-097 AC-4 patterns narrower than their criteria (ad4b705) | fixed in 5efd9ca and 62a3ed0, as round 2 found; no check changed since |
| Important: the physical view named a checkout per tree for -try (831e6c3) | fixed in b6603e3: it names one checkout, score, and merge.log, other.log and parent.log beside it, which is what -try -case T-107 left when run here |
| Nit: acceptance.md said AC-5 has no test (831e6c3) | fixed in b6603e3: a dated note names TestTryRealCases |
| Nit: the time factory evidence takes was not in ship-notes.md (831e6c3) | fixed in b6603e3, under Not checked |
| Not checked: the ten other builds are written by hand | left |
| Not checked: no real replay ran | left |
| Not checked: T-107's check retitles the item | left |
| Not checked: T-108's check uses a locked worktree | left |
| Not checked: T-112's check finds how verdict takes the answer by trying | left |
| Not checked: a bug's test still reads build on a clash with a base test file | left |
| Not checked: TestTryRealCases adds about 40,000 files to make test-churn | left |
| Not checked: make test-fast runs TestTryRealCases too | left |
| Not checked: factory evidence and factory pr take long on this branch | left |

## Review rules

| Rule | Result |
|------|--------|
| Decision log appended to, not edited | yes: D-273 and D-274 are new files, and no other decision changed |
| Checks changed | Makefile and tools/process/replaycases_test.go, comments only; D-273 names both with its reasons |
| Docs the change affects | README, scenarios T-128 and T-145, the development and physical views and the gotchas agree with the code |
| Item status | in-progress, no more than the tests show |
| Plan | every AC-n in a stage, facts with file:line, no owner questions |

## Findings

- no findings
