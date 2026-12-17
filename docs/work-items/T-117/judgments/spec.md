---
judge: spec
verdict: pass
sha: 5b01af92488dd741946a7170fde6958aeef6e558
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is the cases on disk, the Notes list and `go test ./tools/process`; AC-2 is the test's failures on named fixtures; AC-3 is the README text |
| 2 one session's worth | yes | 27 BUG items (BUG-020..BUG-046, all present at 4e0b30f8) traced by D-127's rule; T-074 traced 19 in one session, and a plan can split tracing from case writing |
| 3 scope in and out | yes | Scope names the range, the pin 4e0b30f8, the test, the README; Out names the report run, the spec judge's set, the case format, later BUG items |
| 4 no open call | yes | AC-1 now takes the cause from D-127's blame and only the TESTS `pass` list from `log --outcomes`; the placement rule superseding D-128 and the count are drafted in Notes as the agent's choice |
| 5 within the vision | yes | measuring a judge against past incidents is T-056's line of work, inside M3 |
