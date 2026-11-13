## Not checked

- AC-4's "the total" in `factory log --json`: `--json` still prints the rows only, with `refused` on each, and no totals object (D-013 §5). The total's REFUSED is `runner.Totals`, printed by the table's totals line and the benchmark's `report.json`; D-051 §4 (proposed) records this reading, and the owner may want a totals object instead.
- Two runs of the same item and step whose attempts overlap in time on one clone fold into one step: an entry carries no run id to tell them apart (D-051, "Not met"). Today's runner takes one item at a time per process, so this needs two `factory run` processes on the same item.
- A current session that exits 1 with a JSON result, `is_error` false, no result text and no stderr is logged as a bare `exit status 1`; with at most one turn and $0 it matches the pre-BUG-012 shape and reads as refused. Not seen in this repository's log; restricting the fallback by date would read the time against a merge, which a line does not carry.
- No test runs a refused session through `Inception`, `File` or `Retro`. Each sets `api_error` through the same `apiStatus` helper that `Step`'s path tests, but a dropped assignment there would not fail a test.
- `Report` keeps a second copy of each entry by item and step to order them; not measured, and the log is about 250 lines here.
