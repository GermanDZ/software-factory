---
judge: tests
verdict: fail
sha: 831e6c3ea6d4996bced95b4af7b00989289b0c8e
step_hash: 5def8a236b95
release: v0.4.2-0.20261230153810-7cd9b0e416af
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | tools/replay/checks_acceptance_test.go:529 | pass; on base red (does not build). Runs the Makefile's bench line with a fake claude on a fixture source and reads report.json and the table. On the base's code the report has no criteria, so the assertion itself would fail |
| AC-2 | tools/replay/checks_acceptance_test.go:647 | pass; on base red (does not build). Runs the built tool with -try on eleven sets of pins, a fault at a time, and checks that no session starts. The base has no -try flag |
| AC-3 | tools/replay/checks_acceptance_test.go:797 | pass; on base red (does not build). Fixture pins through Checker.Check, the 36 real criteria read at the merges' first parents, and make check's own TestReplayCasesPinned on a copy with a check and a drop taken away |
| AC-4 | tools/replay/checks_acceptance_test.go:973 | pass; on base red (does not build). Both builds add stopLoop to the base's stop_test.go: the right one scores 3/3, the wrong one reads fail on AC-2, not build |
| AC-5 | tools/replay/realcases/realcases_test.go:39 | pass (109 s); on base red (fails, by assertion: no -try flag). Runs the built tool over the ten real cases and holds the summed counts to benchmarks/README.md |
| smoke | make smoke | smoke: pass |

The results are from factory evidence T-148 at 831e6c3, run with the base's adapter less its mutants command. With that command, evidence had printed nothing when it was stopped after 20 minutes, so there is no Mutants column. The ten mutant patches it had made were read, not run to a result: one (left set to false in checkCriteria) is equivalent to the code, and the tests read above assert on most of the lines the others change. The four does-not-build reds come from score_test.go, in the same package, which uses the new fields.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: AC-5 marked [tried] though a test can reach it (ad4b705) | fixed in 5efd9ca, 62a3ed0 and 7f48a62: the mark is gone and TestTryRealCases runs in make check (D-274) |
| Nit: T-076's check of AC-5 searched the whole brief for the options (ad4b705) | fixed: -try -case T-076 gives 0 faults, and parent.log now has a "does not name the option" line for each of the six options |
| Nit: T-048 AC-2 and T-097 AC-4 patterns narrower than their criteria (ad4b705) | fixed: verify and row match in either order, record is no longer asked for; -try gives 0 faults on both cases |
| Not checked: the ten other builds are written by hand | left |
| Not checked: no real replay ran | left |
| Not checked: T-107's check retitles the item | left |
| Not checked: T-108's check uses a locked worktree | left |
| Not checked: T-112's check finds how verdict takes the answer by trying | left |
| Not checked: a bug's test still reads build on a clash with a base test file | left |
| Not checked: TestTryRealCases adds about 40,000 files to make test-churn | left |
| Not checked: make test-fast runs TestTryRealCases too | left |

## Review rules

| Rule | Result |
|------|--------|
| Decision log appended to, not edited | yes: D-273 and D-274 are new files, and no accepted decision changed |
| Checks changed | Makefile and tools/process/replaycases_test.go, comments only; D-273 names both with its reasons |
| Docs the change affects | one stale line in the physical view, a finding below; README, scenarios T-128 and T-145, the development view and the gotchas agree with the code |
| Item status | in-progress, no more than the tests show |
| Plan | every AC-n in a stage, facts with file:line, no owner questions |

## Findings

- Important: docs/architecture/physical-view.md:49: the replay row says -try leaves `<ID>/<merge|other|parent>/score` and a log beside each, but since 5efd9ca (D-274 point 2) a case's three trees are one checkout, `<ID>/score`, put on each in turn, with `<ID>/<tree>.log`; a person who follows the view to a tree's checkout finds no such directory, and CLAUDE.md asks that a change updates its view in the same commit (benchmarks/README.md and scenario T-128 were updated); write `<ID>/score`, one checkout put on each tree in turn, and `<ID>/<merge|other|parent>.log`; ran: `d=$(mktemp -d); go run ./tools/replay -cases benchmarks/replay/cases.yml -out $d/out -try -case T-107; ls $d/out/T-107` printed merge.log, other.log, parent.log and score, with no merge, other or parent directory
- Nit: docs/work-items/T-148/acceptance.md:11: still says AC-5 has no test and is marked [tried]; name TestTryRealCases in tools/replay/realcases there, or say the line is from before D-274
- Nit: tools/replay/realcases/realcases_test.go:39: factory evidence runs every criterion's tests once per mutant, so this test's 109 s, beside 99 s for tools/replay, is paid again for each of up to ten mutants; evidence with the mutants command had not finished here after 20 minutes. Say so in ship-notes.md, so that the ship session allows for it
