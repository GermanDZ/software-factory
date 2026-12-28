# T-115: ship notes

`check.yml` now runs `make check` on GitHub's `ubuntu-latest` on each push to `main` that changes a file outside `docs/`, and on `workflow_dispatch`, with a 20-minute limit (D-256). It never runs on a pull request and gates nothing. The branch changes paths under `checks:` (`.github/workflows/check.yml`, `tools/process/`), so the owner merges it (D-254); D-256 says what the runs may use of the account's Actions allowance.

The tests judge passed the branch at 215a02a, and no commit since changes anything outside `docs/work-items`, so the ship ran no further review. Its one Nit (the workflow test does not read `continue-on-error`) is left: the workflow has no such key, AC-1 does not ask for it, and changing the test would send the branch back to the judge.

Test plan: `go test -count=1 ./tools/process` passed at the head. The runner's `gate` runs the full gate and the smoke after this session.

## Owed checks

- AC-2 [tried]: after the merge, the merge commit on `main` shows a `check` run, finished green or red within the hour and not cut off by the 20-minute limit; the next merge that changes only `docs/` shows none. A run cut off at 20 minutes calls for a new decision on the limit.
