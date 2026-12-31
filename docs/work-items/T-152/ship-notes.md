Ship, first round (2026-12-31). The tests judge passed 6f71073 and no code commit followed it, so no `/code-review` or acceptance reviewer ran. One fix, D-286's accepted change: `cmd/factory-bridge/steer_acceptance_test.go`, an acceptance test, now clones through `gitfixture.Clone` instead of starting `git clone` itself. Nothing it asserts changed. That removes the build's red gate. The fix is outside `docs/work-items`, so the branch goes back to the tests judge.

Test plan, at 75fa97a: the gate command does not fit in one 600 s call; it was stopped during `make test`, with every package up to `tools/replay` passing. The rest ran separately and passed: the five remaining test packages, `make test-race`, `make lint`, `make build`, `make smoke`.

Gotchas: a session's shell call ends at 600 s, and this gate takes longer; the runner's `gate` is the one whole run.

Ship, second round (2026-12-31). `factory state` reads `verified` at df1391c and origin/main was already merged. No commit outside `docs/work-items` follows the verdict, so no `/code-review` or acceptance reviewer ran. The verdict has no findings. All six criteria are met, so the item is done.

After the second round's gate. It failed at 46ec5a7 on `TestDoneItemsCriteriaAreNamedByTests`: AC-1 and AC-3 to AC-6 were named only in a `const`, which the check does not read. D-287 (proposed) writes each name on its test's first `t.Run` line; no subtest name or assertion changed. At the fix: `make lint`, `tools/process`, `cmd/factory-bridge` and `TestAcceptanceT143Source` pass; the whole gate is the runner's. The fix is outside `docs/work-items`, so the branch goes back to the tests judge.

Gotcha: a criterion's `T-n AC-n` must be literal on the `t.Run(` or `func Test` line; a `const` passes the engine's `built` and fails the gate once the item is `done`.

Ship, third round (2026-12-31). `factory state` reads `verified` at 9938c2d; origin/main was already merged. No commit outside `docs/work-items` follows the verdict, so no `/code-review` or acceptance reviewer ran. The verdict has no findings and no `Pre-existing` line. The item already reads `status: done`. No pull request template.

## Not checked

- Nit: the bridge was not run against a real Kaneo, nor the listing of closed issues against the real GitHub. The routes and the events' `oldPriority`, `newPriority`, `oldStatus` and `newStatus` are from Kaneo's source at `100a37d`, as the plan gives them. The owner's first `--once` is the first contact.
- Nit: a priority a listed person sets on a card in the same minutes the repository is changed to that same value is never answered, since the card then shows no difference. If the repository changes that priority again before the bridge writes the card, the old edit is asked for once, as a pull request the owner can close. Telling it apart needs every card's history on every pass.
- Nit: a session started from the board in the few seconds between the dashboard's SIGTERM and the session's own start is not ended by that signal; the dashboard then waits for it, until the service manager kills both.
- Nit: a filing with no inbox is not held by the pause or the budgets, as one from the dashboard's page is not (D-285).
