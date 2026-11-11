Ship notes for BUG-009: an attempt's cost is the session's total minus the previous attempt's, so `factory log` counts a retried step once.

Test plan run: `factory gate BUG-009` (make check) passed at 2d7665b, after the tests judge's pass at 8f5dc83 (verdict: no findings); `/code-review` run at the shipped head.

Gotchas: `prev` (the previous report) carries the cost baseline; the token baseline is kept apart in `sessionTokens`, because an attempt that prints no `modelUsage` must not reset it.

## Review found

- Fixed: `prev = sess` dropped the token baseline when an attempt reported no `modelUsage`, so a later attempt logged the whole session's tokens. The token baseline is separate again.
- Left: a total that goes down is taken whole (D-026 §2's rule, the item's scope; the test pins it).
- Left: float subtraction can give 1e-16 noise in `cost_usd`; the sums are for display and the budget, and no measure depends on exact cents.
- Left (code review): the delta does not check that a resumed report has the same session id as `prev`; the item's evidence is that resumed attempts report the session's cumulative total, and a mismatch would need the CLI to change that. No test pins it.
- Left (code review): `prev` and `sessionTokens` are two baselines on purpose (an attempt without `modelUsage` must not reset the token one); the gotcha line says so.
- Left: log lines written before this fix are not rewritten (the item's scope; fix notes and gotchas say so).

## Not checked

- No test covers an attempt with no `modelUsage` between two that have it.
