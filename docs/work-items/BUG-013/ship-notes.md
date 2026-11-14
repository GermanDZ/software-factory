## Summary

`factory log` now counts sessions the API refused apart (REFUSED column, `refused` in `--json`) and leaves them out of STEPS, FIRST and RETRIES; the run log entry carries `api_error`. The tests judge passed at f51e321 and no commit of the branch outside `docs/work-items` follows it, so `/code-review` and the acceptance reviewer were not run again. The gate passed at 6e08a03 after the base merge, smoke included.

Test plan: `factory gate BUG-013` (`make check`, `make smoke`), `factory evidence BUG-013`.

Gotchas: `--json` prints rows only, so AC-4's "total" is the table's totals line (D-051 §4, proposed).

## Not checked

- AC-4's "the total" in `factory log --json`: `--json` still prints the rows only, with `refused` on each, and no totals object (D-013 §5). The total's REFUSED is `runner.Totals`, printed by the table's totals line and the benchmark's `report.json`; D-051 §4 (proposed) records this reading, and the owner may want a totals object instead.
- Two runs of the same item and step whose attempts overlap in time on one clone fold into one step: an entry carries no run id to tell them apart (D-051, "Not met"). Today's runner takes one item at a time per process, so this needs two `factory run` processes on the same item.
- A current session that exits 1 with a JSON result, `is_error` false, no result text and no stderr is logged as a bare `exit status 1`; with at most one turn and $0 it matches the pre-BUG-012 shape and reads as refused. Not seen in this repository's log; restricting the fallback by date would read the time against a merge, which a line does not carry.
- No test runs a refused session through `Inception`, `File` or `Retro`. Each sets `api_error` through the same `apiStatus` helper that `Step`'s path tests, but a dropped assignment there would not fail a test.
- `Report` keeps a second copy of each entry by item and step to order them; not measured, and the log is about 250 lines here.
