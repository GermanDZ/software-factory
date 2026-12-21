# T-144 ship notes

## Acceptance tests changed

- `tools/churn/acceptance_t144_test.go`: `t144Ceiling` is 150,000 (was 86,500), `t144Target` is gone, and its table cases follow, as the revised AC-1 (a7bd447a) and the tests judge's finding at 132b33c ask: every bound needs a decision superseding D-236 that records it, and a bound above 150,000 fails whatever a decision says.

## Not checked

- AC-5 `[tried]`: the wall-clock try after the merge is a person's.
- Nit: `/code-review` (high) flagged that `lintEdited` runs the lint tests' `make lint` runs one after another under one lock, which could slow `tools/process` toward its package timeout. Left as is. Measured at the defaults: `tools/process` alone took 46.5 s, against 45.0 s before the change. It passed inside three full `make test-churn` runs and `make test`, far below the 10-minute timeout. AC-5's try measures the suite's wall clock.
