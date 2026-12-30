---
judge: tests
verdict: pass
sha: 25a72791132ed250e0741c0bbb5d202b1652da9a
step_hash: 5def8a236b95
release: v0.4.2-0.20261229210253-23b2b7454037
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/replay/casegate_test.go:201` | pass at 25a7279; red on base (fails, not a build failure); mutants 6/7. Runs the real tool over a real source repository and reads the refs of both `origin.git` and the clone, each tag's commit against the source's, with later, backdated, side-branch, late annotated and lightweight tags and `push.followTags` on; the case, whose gate reads two of the tags, reads `done` in `report.json` |
| AC-2 | `tools/replay/casegate_test.go:256`, its cases at `:262`, `:264`, `:266`, `:268`, `:270`, `:272`, `:274` | pass at 25a7279; red on base (fails, not a build failure); mutants 6/7. Reads the steps and note from `report.json` and the sessions started from the fake's own log; the gate is the real tool; unchanged, reverted, changed, green-gate and no-gate ships are all covered |
| AC-3 | none, `[tried]` | waiting for a try: a paid real run after the merge, which no test can reach |
| smoke | `make smoke` | `smoke: pass`; `gate.md` at the head records a pass at 6fec502 too |
| criteria names | `go test -count=1 -run 'TestDoneItemsCriteriaAreNamedByTests\|Scenario' ./tools/process/` | ok, 0.997s |

The one commit outside `docs/work-items` since 333a1c5, 2187b6cb, wraps the AC-2 table in a `t.Run` that names AC-2; ignoring whitespace it adds three lines and changes no case or assertion. D-270 is new and accepted, D-223 is unedited; the benchmark README, the physical view, the T-128 scenario and the gotcha carry the new rules. The item reads `done`, as the ship step sets it, with AC-3 open under Owed checks.

## Earlier findings

Round 1 (333a1c5) listed no findings; these are the ship notes' Not checked lines.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: a ship whose session timed out or was refused, its gate then red on unchanged work, is not run again (333a1c5) | left: AC-2 names no exception and D-270 §2 says so; `tools/replay/run.go` has not changed since |
| Nit: `/code-review` not run again on bf89fca5 (333a1c5) | left: no code changed since |
| Nit: AC-3 not started (333a1c5) | left: a person's try after the merge |

## Findings

- no findings
