---
judge: tests
verdict: pass
sha: 6f710732cf3d1942b2bc0fbdfb9c7c52dbdf7269
step_hash: 5def8a236b95
release: v0.4.2-0.20261230230407-335b42dfc84e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | cmd/factory-bridge/steer_acceptance_test.go:94 `TestAcceptanceT152CommentsOnce` | pass; red on base; reads the fake forge's issues and the cards after three passes, a restarted dashboard, and a pass cut after each write in turn; the inbox files nothing |
| AC-2 | cmd/factory-bridge/steer_acceptance_test.go:311 `TestAcceptanceT152NotRelayed` | pass; red on base; no write reached the forge, no session ran, the card says so once |
| AC-3 | cmd/factory-bridge/steer_acceptance_test.go:404 `TestAcceptanceT152Requests` | pass; red on base; one issue per card with its link, also when cut short; with no inbox one session, and only under `start` |
| AC-4 | cmd/factory-bridge/steer_acceptance_test.go:630 `TestAcceptanceT152PriorityAndParking` | pass; red on base; one branch and one pull request per change, the board unchanged until the merge, the claimed item's refusal on its card |
| AC-5 | cmd/factory-bridge/steer_acceptance_test.go:783 `TestAcceptanceT152StartsTheReply` | pass; red on base; one session for two comments after the quiet time, none beside a live session, when paused, when stuck or with the budget spent |
| AC-6 | cmd/factory-bridge/steer_acceptance_test.go:939 `TestAcceptanceT152LeavesItToTheRun` | pass; red on base; no session from the bridge with any of the logs, and the reply of a `factory run` in another clone reaches the card |
| smoke | `make smoke` | `smoke: pass` |

Every AC row comes from `factory evidence T-152` at 6f71073. The base output read for AC-6 is red because the base's bridge refuses the new configuration keys with exit 2, as acceptance.md says of every case. That is weaker than a failed assertion, but the assertions read what the bridge, the dashboards and `factory run` left on the forge, the origin and the board, not values the test handed over.

Mutants: 6/10 on every row, since the column runs the whole package. The sample made again by the same command shows that one of the ten does not compile (`internal/dashboard/steer.go:292`), though it seems to count as killed. The table does not name the survivors; by reading, the likely ones are the turn over old done cards, an early next pass, an issue number of 0 and the account limit's threshold, none of which these tests aim at. The turn and the account limit have unit tests, `TestOldCardsAreReadInTurn` and `TestReplyWait`.

Also run here: `internal/bridge`, `internal/dashboard`, `internal/state`, `internal/tools` and `tools/process` pass, as do the reply, inbox and pacing tests of `internal/runner`, and `make lint`. `internal/gitfixture` is red on `TestAcceptanceT143Source` alone (next table), so **the gate stays red until D-286's line is changed**. The full `make check` was not run.

## Earlier findings

No earlier tests verdict exists on this branch; these are the build's Not checked lines in `ship-notes.md`.

| Finding | Now |
|---------|-----|
| `TestAcceptanceT143Source` is red: cmd/factory-bridge/steer_acceptance_test.go:976 starts `git clone` itself | left: still red when run here, and no commit since changed that file (last at 7b7c022). D-286 is accepted and gives the exact change, `gitfixture.Clone(t, s.origin, there)` with its import; the next session that writes code on the branch must make it before the gate can pass |
| Not run against a real Kaneo, nor the closed issues' listing against the real GitHub | left: the plan says so |
| A priority set to the value the repository changes to in the same minutes | left: its reason stands |
| A session started just after the dashboard's SIGTERM | left: its reason stands |
| A filing with no inbox is not held by the pause or the budgets | left: D-285, accepted, says so of the budgets |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: `internal/runner/reply.go` and `internal/tools/relay.go` call the forge with the environment given and print nothing on the process's streams; the one bare `exec.Command` added (internal/tools/relay.go:180) runs `git`, which the rule does not name |

## Diff

| Check | Result |
|-------|--------|
| Decision log | D-283 to D-286 are added; D-065, D-272, D-278 and D-279 change only in their `Superseded in part by` line |
| Docs | the guide, the views, scenarios T-151 and T-152, process.md, vision.md, the README and the gotchas follow the change |
| Acceptance tests | unchanged since 7b7c022, and T-151's are unedited |
| Status | `in-progress`, no more than the tests show |

## Findings

- no findings
