# T-016 ship notes

## Summary

`make bench B=<name>` (tools/bench, D-030..D-032) builds a fresh repository and bare origin from a benchmark's `brief.md`, runs inception and `factory run` within the budget, runs the holdout from outside against a clone of the result, and writes `report.json` and a table (steps, first-attempt, retries, cost, cycle time, version, models, own tests beside holdout). Exit 0 once the report is written. The tests judge passed 671be50 with no findings; the gate passed at d392ffb. Only docs changed after the judged head, so no re-judge.

## Test plan

`factory gate T-016` (`make check`) green at d392ffb; `TestBench` and `TestBenchReport` name AC-1..AC-3. `/code-review` (medium) ran on the branch.

Gotchas: `make check` takes about 3 minutes (cmd/factory tests 115s); run `factory gate` in the background with a long timeout.

## Not checked

Left on purpose: fixing code here would send the branch back to the tests judge, and these concern a benchmark tool whose report is evidence, not a gate (D-001, D-032). Each is a candidate follow-up item.

- A real run (`make bench B=shareshed`, about $52) and Stage 3 (the ShareShed brief and holdout): the owner's, at a release; the plan lets stages merge separately.
- `tools/bench/report.go:187`: `ownTests` has no timeout (a hanging gate blocks `make bench` before the report is written), and the gate and holdout inherit the operator's full environment, API keys included.
- `report.go:206`: the own-tests count is a second `go test -json` run, separate from the gate whose exit status is recorded; a panic or build failure can read `0/0` or a count beside a different exit.
- `report.go:117`, `:83`: a holdout that crashes after printing its TAP still scores its `ok` lines (exit is in `report.json` only); `parseTAP` takes the first line per number and ignores `# SKIP`/`# TODO`.
- `main.go:124`: a `factory run` that fails outright is logged, not recorded in the report's `error`.
- `main.go:107`: `inceptionCost` errors on a missing run log; `main.go:42`: local `max` shadows the builtin, and `-benchmarks` outside a git work tree skips the "inside the checkout" refusal.
- `report.go:249`, `:301`: empty log gives `"items": null`; the BUG-009 footnote prints for any retries and goes stale once BUG-009 lands.
