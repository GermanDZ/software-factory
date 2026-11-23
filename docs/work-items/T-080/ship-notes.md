# T-080 ship notes

## Not checked

- Important: internal/runner/study.go: an observed analyst can still file by running a factory binary at an absolute path or through `go run ./cmd/factory`, which no `--disallowedTools` rule matches. `Bash(factory:*)`, `Bash(bin/factory:*)` and `Bash(./bin/factory:*)` are denied. The plan and D-145's Consequences record this as a known limit, not a fence: the runner pushes no filing when `filings` is 0, so such a filing stays local. Closing it is filesystem isolation, which belongs to the operator (D-096).
- Nit: internal/runner/study.go: `## Walks that left none` counts every record on the day's branch, an earlier same-day study's records included. A pair whose walks all failed in this run can therefore read as walked; this run's walk errors are still listed beside the counts. Left as is because the analyst reads every record on the branch, and the counts describe that branch.
- Nit: internal/runner/study.go: when the analyst commits nothing and a stale local `docs/study-<date>` from an earlier same-day study exists, the runner's push of it is refused as non-fast-forward, and that error joins the stuck line beside `no new report`. Left as is: the outcome and the reason are still right.
- Nit: internal/runner/study.go: `--journey` and a report's journey cell match the id as its file spells it (`J-1` is not `J-01`). This follows `factory walk` (D-144 §2), and the prompt gives the exact ids.
- Nit: c4a7b87 changed the analyst's runtime flow, and its view edits landed in the next commit, 31829ce. The branch holds both; history was not rewritten.
- Pre-existing: `factory retro`'s nested filings are never pushed (D-121's Consequences). Filed as T-083 on its local filing branch `docs/T-083-file`; the runner pushes that branch after this session (D-121).
