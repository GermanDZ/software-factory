---
judge: tests
verdict: pass
sha: 9938c2d6346a044aafe1690b8d5bd1dc3a935d1c
step_hash: 5def8a236b95
release: v0.4.2-0.20261231022440-7faa4e57a6a7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | cmd/factory-bridge/steer_acceptance_test.go:98 `TestAcceptanceT152CommentsOnce` | pass; red on base; counts comments and issues on the fake forge and replies on the cards over repeated passes, a restarted dashboard and a pass cut after each write in turn; `factory inbox` files nothing |
| AC-2 | cmd/factory-bridge/steer_acceptance_test.go:313 `TestAcceptanceT152NotRelayed` | pass; red on base; no write reached the forge and no session ran, also with `start` on; each card says so once |
| AC-3 | cmd/factory-bridge/steer_acceptance_test.go:409 `TestAcceptanceT152Requests` | pass; red on base; one issue per card through `/request`, its link on the card, also when cut short; with no inbox one session, and only under `start` |
| AC-4 | cmd/factory-bridge/steer_acceptance_test.go:635 `TestAcceptanceT152PriorityAndParking` | pass; red on base; one branch and one pull request per change, each refusal on its card, the board unchanged until the merge reaches the base |
| AC-5 | cmd/factory-bridge/steer_acceptance_test.go:817 `TestAcceptanceT152StartsTheReply` | pass; red on base; one session given both comments after the quiet time; none beside a live session, when paused, when stuck or with the budget spent |
| AC-6 | cmd/factory-bridge/steer_acceptance_test.go:943 `TestAcceptanceT152LeavesItToTheRun` | pass; red on base; no session from the bridge with any of the four logs; the reply of a `factory run` in another clone reaches the card |
| smoke | `make smoke` | `smoke: pass`, exit 0, run here at 9938c2d; gate.md's Smoke section says pass at 3c3181a |

The AC rows come from `factory evidence T-152` at 9938c2d. Every base row reads `red (fails)`; acceptance.md says why: the base's bridge refuses the new configuration keys with exit 2. That is weaker than a failed assertion on the outcome, but the assertions read what the built bridge, real dashboards and `factory run` left on the fake forge, the origin and the cards, not values the test handed over.

Mutants: 6/10 on every row, since each runs the whole package. The table does not name the survivors and they were not looked into.

Also run here and passing: `internal/bridge`, `internal/dashboard`, `internal/tools`, `TestDoneItemsCriteriaAreNamedByTests`, `TestDecisionsAreWellFormed` and `TestAcceptanceT143Source`. The full gate was not run again here; gate.md records it passing at 3c3181a, and the commits after that touch only docs/work-items and D-287 with its verdict.

## Earlier findings

Neither earlier round listed a finding. The one commit since df1391c outside docs/work-items that changes code is 3c3181a, in the acceptance tests only.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not run against a real Kaneo, nor the closed issues' listing against the real GitHub | left: no commit since changed that code |
| A priority set to the value the repository changes to in the same minutes | left: no commit since changed that code |
| A session started just after the dashboard's SIGTERM | left: no commit since changed that code |
| A filing with no inbox is not held by the pause or the budgets (D-285) | left: no commit since changed that code |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: the lines added under `internal/runner` and `internal/tools` hold no `os.Stdout`, `os.Stderr` or `os.Getenv`; their one bare `exec.Command` runs `git show-ref`, which the rule does not name |

## Diff

| Check | Result |
|-------|--------|
| Decision log | D-283 to D-287 are added; D-065, D-272, D-278 and D-279 change only in their `Superseded in part by` line |
| Acceptance tests | +8 −6 since they were recorded, all named by accepted decisions: D-286's `gitfixture.Clone` and its import, and D-287's five `t.Run(name, …)` lines written as literals. Compared by script, each literal equals its `const name`; no assertion changed |
| Docs | the guide, the views, scenarios T-151 and T-152, process.md, vision.md, the README and the gotchas are in the diff; none changed since the last round |
| Status | `done`, no more than the tests show: all six criteria are named and pass |

## Findings

- no findings
