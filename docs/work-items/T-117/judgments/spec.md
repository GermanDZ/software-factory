---
judge: spec
verdict: fail
sha: 11cabc6a46c8ff8d4c3ca9b8215dd5ffe1e39716
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 |
| 2 one session's worth | yes | T-074 traced 19 BUG items in one session; a plan can split tracing from case writing |
| 3 scope in and out | no | Why, Scope: the BUG range |
| 4 no open call | no | AC-1 against `TestJudgeEvalIncidents` and D-128; AC-1 against the Notes' draft decision |
| 5 within the vision | yes | |

## Findings

- 4 no open call, AC-1: "split between tune and test by T-074's rule, and the checks `tools/process` makes of the set pass" cannot both hold as the checks stand: `tools/process/judgeevalincidents_test.go:27` pins every non-seed case's item to `testsPassedAt867947a`, so any item traced from BUG-020 on fails it, and D-128's alternation over all new cases ordered by item id would move cases already placed (the README says so of T-066/T-068/T-069). Draft in Notes the decision that supersedes D-128 for cases after 867947a (e.g. the new cases continue the alternation from where each of incidents and controls left off, ordered by item id, and the pinned list is extended to items `factory log --outcomes` reads with TESTS `pass` at a named sha), and rewrite AC-1 to name that rule and that the check is extended to the new pin.
- 4 no open call, AC-1 and Notes: AC-1 says "at least 30 cases" while the Notes' draft decision says to file what there is when fewer can be traced, so a build that finds 12 incidents either fails AC-1 or reopens it. T-074 traced 3 of 19 BUG items; reaching 30 needs about 10 incidents among BUG-020..BUG-046. Pick one: make AC-1 "every BUG item from BUG-020 to BUG-NNN is either a case or listed in the item's Notes with the reason it is no case, and every incident added has a control" (the count then follows from the trace), or keep 30 and say how the gap is made up (controls alone break the controls ≥ incidents rule only one way, so say whether extra controls count).
- 3 scope in and out, Why and Scope: "up to BUG-031" is stale (`docs/work-items/` holds BUG items to BUG-046) and the Scope names no range. State the BUG items traced (BUG-020 to the highest on `origin/main` at a named sha) and the sha the outcomes are read at, as T-074 pinned 867947a.
- 1 testable from outside, AC-2: "each control names its merged pull request" has no field in T-056's case format (`evals/judges/README.md`: `repository`, `commit`, `item`, `kind`, `answer_key`, `base`, `branch`), and T-074 put changing that format out of scope, so a test cannot tell where to look. Say where it goes (the body, as `#NNN`, or a new frontmatter field, with the format change and its check in scope), and likewise where an incident names its BUG item (the body's trace, per D-127). Also say "tests-passed change" means `commit` equals the `sha:` of the item's passing tests verdict, as `TestJudgeEvalIncidents` checks.
