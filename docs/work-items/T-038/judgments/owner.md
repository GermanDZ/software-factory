---
judge: owner
verdict: answered
sha: eb888853f59bda7e2d42dc2bd86e0ccbcb29bf7f
---

## Reasons

- No D-054 §2 case holds: the loop is about how AC-2 is worded, which is the owner judge's to settle (scope and criteria, D-054 §2), not a deploy, deletion, outside send, payment or exposure. The person-started `factory adopt`/`factory run` (D-084 §3, D-054 §2 case 3) stays out of this item, in the pilot item's Notes.
- Rounds 1 and 2 were met by earlier revisions (real-run outcomes moved to the pilot item, title and done condition rewritten, D-084 cited); only round 3's AC-2 finding stood.
- AC-2 rewritten as the round 3 judge proposed: it is stated on the item file the build commits (`status: pending`, `kind: chore`, `milestone: M2`, `depends_on: [T-038]`, the title, `AC-1` to `AC-16` from Notes "Pilot item"), added by a `docs(T-038)` commit; `factory status --json` is kept only for what it does give, the item's id and no parse error, which holds before and after T-038 merges.
- A line in Notes "Kind" says why AC-2 does not read `factory status --json`'s rows for `depends_on` or `pending` (they carry neither; `internal/state/state.go`, as the judge cited). Draft decisions and answered notes left as they were.

## Read

- CLAUDE.md
- docs/process.md §3 (in the brief)
- docs/work-items/T-038.md
- D-084 and D-054 (in the brief)
- the spec judge's three rounds (in the brief); `internal/state/state.go` not opened, its cited lines taken from the round 3 finding
