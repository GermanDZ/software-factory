# T-116 ship notes

## Summary

This branch adds the two `v0.3.0` reports (`benchmarks/shareshed/reports/v0.3.0.json`, `benchmarks/judge-eval/reports/v0.3.0.json`) and the retrospective `docs/retros/2026-12-17.md`, with a test under `tools/process/` for each of AC-1 to AC-3. `origin/main` was already merged at ship. No commit outside `docs/work-items` follows the tests verdict at c37bd8e, so no `/code-review` ran at ship and no acceptance reviewer was started.

The branch changes three files under `checks:` (`tools/process/`, named in D-269), so the gate leaves the merge to the owner (D-254): read those three files, then merge by hand.

## Test plan

- `go test -count=1 ./tools/process -run '^(TestShareShedReportV030|TestJudgeEvalReportV030|TestRetroAfterV030|TestJudgeEvalReport)$'`, run at ship.
- The full gate and the smoke are the runner's, recorded in `gate.md`.

Gotchas: a `fail`, exit 3, in `gate.md` whose log ends on `make check passed` is the owner-merge exit, not a red gate.

## Not checked

- Nit: who started the two paid runs. D-211 §1 gives them to a person at a terminal; the commit that adds the reports (f3e4046b) says a Claude session started both at the owner's request, from a clean worktree at `v0.3.0`. This build started neither. It checked that the worktree `../software-factory-bench/v0.3.0-src` is clean at the tag's commit (171d4fa6), and that both committed files are byte for byte the runs' `report.json` (`shasum`). D-211 is left as accepted: its reason, that a build session cannot hold the command, still stands.
