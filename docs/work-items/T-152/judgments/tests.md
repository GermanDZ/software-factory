---
judge: tests
verdict: pass
sha: df1391c971b457eefe38358bb8b94ba808c9684e
step_hash: 5def8a236b95
release: v0.4.2-0.20261230230407-335b42dfc84e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | cmd/factory-bridge/steer_acceptance_test.go:96 `TestAcceptanceT152CommentsOnce` | pass; red on base; counts comments and issues on the fake forge and replies on the cards over repeated passes, a restarted dashboard, and a pass cut after each write in turn; `factory inbox` files nothing |
| AC-2 | cmd/factory-bridge/steer_acceptance_test.go:313 `TestAcceptanceT152NotRelayed` | pass; red on base; no write reached the forge and no session ran, also with `start` on; the card says so once |
| AC-3 | cmd/factory-bridge/steer_acceptance_test.go:406 `TestAcceptanceT152Requests` | pass; red on base; one issue per card through `/request`, its link on the card, also when cut short; with no inbox one session, and only under `start` |
| AC-4 | cmd/factory-bridge/steer_acceptance_test.go:632 `TestAcceptanceT152PriorityAndParking` | pass; red on base; one branch and one pull request per change, the refusals on their cards, the board unchanged until the merge reaches the base |
| AC-5 | cmd/factory-bridge/steer_acceptance_test.go:785 `TestAcceptanceT152StartsTheReply` | pass; red on base; one session given both comments after the quiet time; none beside a live session, when paused, when stuck or with the budget spent |
| AC-6 | cmd/factory-bridge/steer_acceptance_test.go:941 `TestAcceptanceT152LeavesItToTheRun` | pass; red on base; no session from the bridge with any of the four logs; the reply of a `factory run` in the other clone, now made by `gitfixture.Clone`, reaches the card; also run alone here: `--- PASS` |
| smoke | `make smoke` | `smoke: pass`, exit 0, run here; gate.md's Smoke section says pass at a2baea9 |

The AC rows come from `factory evidence T-152` at df1391c. Every base row reads `red (fails)`; acceptance.md says why: the base's bridge refuses the new configuration keys with exit 2. That is weaker than a failed assertion, but the assertions read what the built bridge, real dashboards and `factory run` left on the fake forge, the origin and the cards, not values the test handed over.

Mutants: 6/10 on every row, since each runs the whole package. The table does not name the survivors and they were not sampled again here.

Also run here and passing: `make lint`, `internal/bridge`, `internal/dashboard`, `internal/state`, `internal/tools`, the reply and inbox tests of `internal/runner`, and `TestAcceptanceT143Source`. The full gate was not run again here; gate.md records it passing at a2baea9, and the one commit after that is the gate's own record.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| `TestAcceptanceT143Source` is red: steer_acceptance_test.go:976 starts `git clone` itself (Not checked, 6f71073) | fixed in 75fa97a: the line is D-286's `gitfixture.Clone(t, s.origin, there)`; the test passes here |
| Not run against a real Kaneo, nor the closed issues' listing against the real GitHub | left: no commit since changed that code |
| A priority set to the value the repository changes to in the same minutes | left: no commit since changed that code |
| A session started just after the dashboard's SIGTERM | left: no commit since changed that code |
| A filing with no inbox is not held by the pause or the budgets (D-285) | left: no commit since changed that code |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: `internal/runner/reply.go` and `internal/tools/relay.go` reach the forge with the environment given and print nothing on the process's streams; the bare `exec.Command` in `tools.Pushed` runs `git`, which the rule does not name |

## Diff

| Check | Result |
|-------|--------|
| Decision log | D-283 to D-286 are added; D-065, D-272, D-278 and D-279 change only in their `Superseded in part by` line |
| Acceptance tests | one change since they were recorded, +3 −1 in steer_acceptance_test.go, exactly the one D-286 (accepted) names; same clone and identity, no assertion changed |
| Docs | the guide, the views, scenarios T-151 and T-152, process.md, vision.md, the README and the gotchas are in the diff; none changed since the last round |
| Status | `in-progress`, no more than the tests show |

## Findings

- no findings
