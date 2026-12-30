---
judge: tests
verdict: pass
sha: 333a1c53f822c56e5b23de3fc270b0dc72b22095
step_hash: 5def8a236b95
release: v0.4.2-0.20261229210253-23b2b7454037
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/replay/casegate_test.go:201` | pass at 333a1c5; red on base (an assertion, not a build failure); mutants 6/7. Runs the real tool over a real source repository; reads the refs of both `origin.git` and the clone, each tag's commit against the source's, with late, backdated-later, side-branch and lightweight tags and `push.followTags` on; the case, whose gate reads two of the tags, reads `done` in `report.json` |
| AC-2 | `tools/replay/casegate_test.go:260`, `:262`, `:264`, `:266`, `:268`, `:270`, `:272` | pass at 333a1c5, all seven; red on base (a mutant's log shows the assertion's own message, `sf-build sf-ship sf-ship` where one ship is wanted); mutants 6/7. Reads steps and note from `report.json` and the sessions started from the fake's own log; both sides, changed and unchanged work, are covered |
| AC-3 | none, `[tried]` | waiting for a try: a paid real run after the merge, which no test can reach |
| smoke | `make smoke` | `smoke: pass` |
| process tests | `go test -count=1 ./tools/process/` | ok, 78.7s |
| T-128 AC-2 | `TestAcceptanceT128Prepare` | pass: still no tag past the base |

`stuckOnGate` matches the text ` failed with exit `, which is what `internal/tools/gate.go:252` writes when the gate command ran and failed; the AC-2 tests go through that real tool, so a reworded message turns them red. D-270 is new and D-223 is unedited; the benchmark README, the physical view, the T-128 scenario and the gotcha carry the new rules; the item reads `in-progress`.

## Earlier findings

No earlier tests verdict is on this branch; these are the ship notes' Not checked lines.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: a ship whose session timed out or was refused, its gate then red on unchanged work, is not run again (50babb7) | left: AC-2 names no exception, D-270 §2 says so and is accepted; no commit since changed the code |
| Nit: `/code-review` not run again on bf89fca5 (50babb7) | left: that commit's changes were read here and its cases (signed base, refused gate) have passing tests |
| Nit: AC-3 not started (50babb7) | left: a person's try after the merge |

## Findings

- no findings
