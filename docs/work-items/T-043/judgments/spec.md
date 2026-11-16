---
judge: spec
verdict: fail
sha: 970eec7af38fbd2b67be959a0fd942ffca56ed3a
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2, AC-3 |
| 2 one session's worth | yes | a brief, a `sh` holdout, a stub fixture, two tests and a README; a plan can split brief/holdout from the conformance and bench tests |
| 3 scope in and out | yes | Scope lists in and out (real run, reports, `tools/bench` follow-ups, a second benchmark) |
| 4 no open call | no | AC-2 against AC-3: how many checks the holdout reports |
| 5 within the vision | yes | M1 (b) and the holdout measure, `docs/vision.md` Milestones and Measures; the paid run stays out |

## Findings

- 1 testable from outside, AC-1: the criterion is a diff against a file that is not in git (the 2026-11-07 prompt in the owner's main checkout's ignored `benchmarks/shareshed/shareshed/.git/factory/sessions/`), so no test in this repository, in CI or in another clone, can reach it, and a criterion must be named by a test; rewrite AC-1 to what a test reads from the repository, e.g. "AC-1 benchmarks/shareshed/brief.md ends with one section 'How the association will try it' naming make serve, $PORT, $DATA_DIR and, for each of sign up, approve a member, list a tool, reserve it, return it and rate the lender, the HTTP JSON request and the status code and fields of its answer; the text before that section hashes to the sha256 recorded in benchmarks/README.md", and move "the text before the section is the 2026-11-07 brief, unchanged" to Notes as the by-hand check the build does once when it records that hash.
- 1 testable from outside, AC-2 and AC-3: "a server built from that section alone" is a provenance condition, not an outcome, and the Notes put that server "outside the checkout" as a throwaway, so no committed test can start it and both criteria are unreachable by a test; rewrite AC-2 and AC-3 against a stub committed as a test fixture (e.g. `tools/process/testdata/shareshed-stub/` with a `make serve` target, and one switch per broken behaviour for AC-3), drop "built from that section alone" from AC-2, and change the Note to say the stub is written from the appended section alone and committed as that fixture, never from a generated repository.
- 4 no open call, AC-2 and AC-3: AC-2 says TAP with "one ok line per scenario" and lists six, while AC-3 expects separate ok/not ok lines for four compositions (overlapping dates refused, unapproved member cannot reserve, returned tool available again, rating shown on the lender), so whether N is six, ten, or something else is left for a later session to reopen, and AC-5's "total checks for ShareShed's scenarios" depends on it; state the check list once, e.g. AC-2 "prints 1..10, one ok line per check: the six scenarios and the four compositions of AC-3", and have AC-5 assert that total.
