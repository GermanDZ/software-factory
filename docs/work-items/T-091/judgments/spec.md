---
judge: spec
verdict: fail
sha: 2eaf755a9173ba99d81e791443651f449c6cb57c
step_hash: 39a04210de02
release: v0.2.1-0.20261206112256-123946df34f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4, AC-5 |
| 2 one session's worth | yes | four parts (step, status, dashboard, `also`) a plan can stage; Notes already allow splitting AC-4 off |
| 3 scope in and out | yes | Scope lists in and out (no grading, T-089, T-090, old verdicts) |
| 4 no open call | yes | the format, engine-reports/step-requires, `also` and one-feature calls are drafted in Notes |
| 5 within the vision | yes | the person's queue of D-054 §2 (`docs/vision.md:42`); no grading by the engine |

The cited lines hold: `steps/judge-owner.md` asks a person verdict only for the case and has only `## Reasons`/`## Read`; `internal/state/tried.go:25-28` and `:71` read one record per criterion; a note rides on an open try row (`tried.go:79-80`, shown by `cli.go:1046`).

## Findings

- 1 testable from outside, AC-4: "closes only its own and prints a note naming the entry" names no place for the note. A note today rides on an open try row (`internal/state/tried.go:79-80`), but here the record closes its own criterion, so its row is gone, and the bad entry names no open `[tried]` criterion, so it has no row either; Notes' "a note on the record's row" points at a row that is not printed. A test cannot tell where to look. Smallest rewrite: say where the note is printed, for example "`factory status --all` prints a note line naming the record's path and the entry (under the done item's row, or in the notes section of `--json`)", and keep the rest of AC-4.
- 1 testable from outside, AC-5: its second half ("write one record `docs/work-items/T-085/tried/AC-2.md` with `also: [T-086/AC-3]` ... both try rows go") is marked `[tried]` but is test-reachable: that a record with `also` removes both rows is AC-4's fixture test. The only person part, timing `make test` on a quiet Mac, is T-085 AC-2's and T-086 AC-3's own try, not this item's work; it also leaves AC-5 open until an unrelated measurement is done. Smallest rewrite: drop the second half, so AC-5 reads "[tried] after the merge, run `factory status --all` and `factory dashboard` on this repository with the next `needs-person` row the owner judge writes: the row states what the work was doing, the options, the pick and what is blocked, and you can answer it without opening another file"; leave the shared T-085/T-086 record as a Notes line for whoever does that try.
