# T-030 ship notes

Summary: the tests judge passed e59ffc8 (no findings) and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run. The gate and smoke pass at efa7676; evidence is all pass.

Test plan: `factory gate T-030` (`make check`, `make smoke`), `factory evidence T-030`.

Gotchas: a branch that still edits `scenarios.md` (BUG-013 above) must move its edit into `docs/architecture/scenarios/<n>.md`.

## Open branches that touch the scenarios

Read on 2026-11-14 against `origin/main` at e1b3877 (`git log origin/main..<branch> -- docs/architecture/scenarios.md`, and each branch's `docs/work-items` diff for a `scenarios.md#` entry):

- `fix/BUG-013-factory-log-counts-a-session-the-api-ref` (PR #63) edits scenarios 3, 13 and 19 inside `scenarios.md`. Whichever merges second conflicts once: its edits move into `docs/architecture/scenarios/3.md`, `13.md` and `19.md`.
- `feat/T-006-parallel-run` has a commit touching `scenarios.md` but no diff left against the base, so it does not conflict.
- No open branch's plan names a `scenarios.md#<N>-…` section in its `## Read first`.

## Not checked

- That every "scenario <n>" reference names the use case its sentence means: each of the 17 on the base was read against its target's heading by hand, and only `scenarios.md:779` was wrong (25 for 26, now 26); the test can only check that the scenario exists.
- References in work items and decisions (D-045's "Scenario 17", old plans' `scenarios.md#…` entries): history, not checked by design (D-052 §5); the frozen numbers keep D-045's resolving.
- The frozen list against the base's headings runs only where commit e1b3877 is in the clone; in a shallow clone the subtest logs that and checks the files against the list alone.
