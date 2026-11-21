---
judge: spec
verdict: owner
sha: 3b0074b3694b8d94feaf29a952804811b01b7904
step_hash: 39a04210de02
release: v0.1.1-0.20261121080111-59480fa4d646
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2 |
| 2 one session's worth | yes | split: cases (AC-2), then the run and the row (AC-1, AC-3) |
| 3 scope in and out | yes | Scope |
| 4 no open call | no | AC-1 (who tags, who runs, at what budget); Notes (who writes the answer keys) |
| 5 within the vision | yes | vision.md M3 names this report |

## Findings

- owner, D-005 §3 case 3 and case 2, AC-1: the report must come from "the binary of a tagged release", and the only tag, `v0.1.0` (2026-11-16, `4f591d1`), predates T-056, so no release holds `tools/judgeeval`; a new tag is needed, and D-015 says "only the owner pushes release tags; no session does" (a tag publishes a release, outside the repository). The run itself spends money: the Makefile says "A real run spends money; nothing runs it but a person", and its default `BUDGET` of 20 USD is above the adapter's `max_budget_usd: 10` per session, as D-038 §2 kept the same kind of run's cost for the owner to approve. The owner says which tag (or that a tag is cut at the next release), who runs `make judge-eval J=tests SET=test` at it, and the budget; the item then records that answer in its Notes.
- 1 testable from outside, AC-1: "the latest tag named in the item" names nothing, since the item names no tag, so the test has no tag to look for; name the tag in AC-1 (e.g. "`benchmarks/judge-eval/reports/v0.2.0.json`") or a field the test reads (e.g. `release_tag:` in the Notes), once the owner has answered the finding above.
- 1 testable from outside, AC-2: "every item T-049's report reads as reworked after a tests judge `pass`" is a moving set (`factory log --outcomes` changes with every merge), so no test can say which cases must exist; pin it: name the base commit or date the report is read at, or list the item ids in the criterion (or its Notes), and say the test checks that each listed id has an `incident` case under `evals/judges/tests/{tune,test}/`.
- 4 no open call, Notes ("a person or the retrospective writes each key"): who writes the one-sentence answer keys AC-2 requires is left open, and a build session cannot wait for a person; decide it in the Notes (the build session writes each key from the fix commit that names the item, agent's choice) or as a proposed decision.
- 4 no open call, AC-2: how cases split between `tune` and `test` is left as "each in `tune` or `test`"; since the item's Out keeps tuning on the tune set and the report reads the test set, say the rule (e.g. alternate by id, or the newest half to `test`) so the next session does not reopen it.
