Ship notes for BUG-009: an attempt's cost is the session's total minus the previous attempt's, so `factory log` counts a retried step once.

Test plan run: `factory gate BUG-009` (make check) passed at 167af74; `go test ./internal/runner` passed after the review fix.

Gotchas: `prev` (the previous report) carries the cost baseline; the token baseline is kept apart in `sessionTokens`, because an attempt that prints no `modelUsage` must not reset it.

## Review found

- Fixed: `prev = sess` dropped the token baseline when an attempt reported no `modelUsage`, so a later attempt logged the whole session's tokens. The token baseline is separate again.
- Left: a total that goes down is taken whole (D-026 §2's rule, the item's scope; the test pins it).
- Left: float subtraction can give 1e-16 noise in `cost_usd`; the sums are for display and the budget, and no measure depends on exact cents.
- Left: log lines written before this fix are not rewritten (the item's scope; fix notes and gotchas say so).

## Not checked

- The head after the review fix has not been seen by the tests judge; the ship runs again after its pass.
- No test covers an attempt with no `modelUsage` between two that have it.
