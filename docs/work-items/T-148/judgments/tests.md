---
judge: tests
verdict: fail
sha: ad4b705de2a2ce7a4fe867a7bd4078a6a446f41d
step_hash: 5def8a236b95
release: v0.4.2-0.20261230153810-7cd9b0e416af
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | tools/replay/checks_acceptance_test.go:529 | pass; on base red (does not build: other test files of the package use the new names; the assertions read `criteria`, `dropped` and a DROPPED column the base does not print); mutants 9/10. Runs the Makefile's line and the tool as a process with a fake claude, and reads report.json and the table |
| AC-2 | tools/replay/checks_acceptance_test.go:647 | pass; on base red (does not build; the base has no `-try` flag); mutants 9/10. The built tool on eleven sets of pins: exit codes, and the case, criterion and tree named |
| AC-3 | tools/replay/checks_acceptance_test.go:797 | pass; on base red (does not build; the base refuses no pin for a criterion); mutants 9/10. Reads the 36 criteria at the merges' first parents, and runs make check's own test on pins with a check and a drop taken away |
| AC-4 | tools/replay/checks_acceptance_test.go:973 | pass; on base red (does not build; the base has no criteria score); mutants 9/10. The right build with the clashing helper reads 3/3, the wrong one `fail` on AC-2 alone |
| AC-5 [tried] | none | waiting for a try; the mark is a finding below. Run by this judge at the head, a case at a time: ten exits 0, 34 checked, 2 dropped, 0 faults in all, as benchmarks/README.md states |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

No earlier tests verdict is on the branch. The lines below are ship-notes' Not checked, written in ba4a856; no later commit changed the files they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| the ten other builds are by hand, so a check can still ask too much of another design (ba4a856) | left |
| no real replay ran (ba4a856) | left |
| T-107's check retitles the item (ba4a856) | left |
| T-108's check locks the worktree (ba4a856) | left |
| T-112's check finds how `factory verdict` takes the answer from its usage (ba4a856) | left |
| a bug's test still reads `build` on a clash with a file the base had (ba4a856) | left |

## Review rules

| Rule | Result |
|------|--------|
| decision log appended to, none edited | holds: D-273 is new and names the parts of D-223 it supersedes; D-223 is unchanged |
| docs the change affects | holds: benchmarks/README.md, the development and physical views, scenarios T-128 and T-145, and docs/gotchas.md state the new score |
| changes under `checks:` named by a decision | holds: D-273 names `Makefile` and `tools/process/replaycases_test.go`; both changes are comments alone |
| status against the tests | holds: `in-progress` |
| plan rubric | holds: each AC-n is in a stage, facts carry file:line, no owner question |

## Findings

- Important: docs/work-items/T-148.md:14: AC-5 is marked `[tried]`, but a test can reach it from outside: it is a command with no session and no spend, judged by its exit code and two printed counts, and nothing in it is a matter of feel, visuals or hardware (D-085; the spec judge raised the same). Until a person runs it, nothing in make check notices a real check that stops being fair, since AC-2's test uses fixtures and TestReplayCountsInREADME only counts pins; drop the mark and "after the merge", and add a test named "T-148 AC-5" that runs the built tool with `-try` over the real cases (one parallel subtest a case; the ten took under five minutes one by one here, beside other load) and compares the exit codes and summed counts with the README's; ran: `go run ./tools/replay -cases benchmarks/replay/cases.yml -out <empty dir outside the checkout> -try -case T-107` printed `total: 1 checked, 0 dropped, 0 faults`
- Nit: benchmarks/replay/checks/T-076/check_test.go.txt:202: the options half of TestAC5 searches the whole judge-owner brief, whose step text at the first parent already says build again, re-plan, split, park and person for the tests judge's loop, so it can never fail: the first parent's log has no `does not name the option` line. A build that names no options for a build-stop item still passes AC-5; search only the text about build stops, or say in the check that this half is not measured
- Nit: benchmarks/replay/checks/T-048/check_test.go.txt:82 and benchmarks/replay/checks/T-097/check_test.go.txt:152: two patterns are narrower than their criteria. T-048 AC-2 refuses "put `verify` as a row in the Criteria table", and T-097 AC-4 wants the word `record` where a help line could say the owner's own call replaces a decision; widen both
