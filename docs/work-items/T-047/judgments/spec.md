---
judge: spec
verdict: fail
sha: 75d9471cd65d77b1267c25cb24dde74ff5b606db
step_hash: 39a04210de02
release: v0.1.1-0.20261120180711-0577980bafec
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | each AC is a brief's text, a state, `factory status` notes or a pull request body |
| 2 one session's worth | yes | what is left beyond T-054 is small |
| 3 scope in and out | no | Scope, Why |
| 4 no open call | no | AC-1, AC-2, AC-3, AC-5 |
| 5 within the vision | yes | M3 names "findings carry a severity" |

T-054 (done) and D-079 (accepted, 2026-11-17) already put a severity on every tests finding. The vocabulary is `Important`, `Nit`, `Pre-existing`, a line with no severity reads as `Important`, and the verdict fails only on an `Important` line (`steps/judge-tests.md:139-149`, `steps/build.md:36-41`, `steps/ship.md:95-103`). The item was written as if none of that exists.

## Findings

- 4 no open call, AC-1 and AC-5: the four tags `[must-fix]`, `[should-fix]`, `[nit]`, `[pre-existing]` and the "untagged reads as `[must-fix]`" rule replace D-079 §1-§3's accepted vocabulary (`Important`, `Nit`, `Pre-existing`, with untagged read as `Important`) without saying so. A later session would reopen the conflict. Smallest rewrite: keep D-079's three severities and drop AC-1 and AC-5, which `steps/judge-tests.md` already satisfies. If a fourth level (`should-fix`) or new spellings are really wanted, say so in Notes and draft a decision there that supersedes D-079 §1-§2, naming how old `Important` lines read.
- 3 scope in and out, Why and Scope: the Why says "a tests verdict is pass or fail, and every finding of a fail is the build's whole job (D-017)", and the "In" list repeats what T-054 shipped, but D-079 §3 changed that rule and T-054 is done. Smallest rewrite: restate the Why as the gap left after T-054, and limit In to that gap: the engine, not the ship session, carrying a pass's non-`Important` lines into the pull request (AC-2); separate headings in a refuted item's notes (AC-3); filing `Pre-existing` lines (AC-4). Add T-054 and D-079 to Related, and put "the severity vocabulary itself (D-079)" under Out.
- 4 no open call, AC-2: D-079 §4 and `steps/ship.md:100-103` have the ship session copy `Nit` and `Pre-existing` lines into `ship-notes.md`'s `## Not checked`, which `factory pr` already carries. AC-2 has `factory pr` list them itself, with the reason `tests judge: <tag>`. The item does not say whether the ship's copy stops, or how pr avoids printing a line twice when both write it. Smallest rewrite: record in Notes which one carries the lines (pr reads the verdict, and the ship step stops copying them), and state AC-2 in D-079's severities.
- 4 no open call, AC-3: a `refuted` verdict is deleted by the build's fix commit (D-017 §6), so the non-blocking lines of a fail can be lost when the next pass does not repeat them. AC-3 says only that the build "may leave" them. Smallest rewrite: say where a left line goes (under `## Not checked` in `ship-notes.md`, as `steps/build.md:39-41` already says) or that the next judge's `## Earlier rounds` (D-079 §5) carries it, and use D-079's severity names for the two headings.
- 3 scope in and out, Notes: "fourth landscape read, 2026-11-17" in the Why does not match `docs/landscape.md`, where the tagging row is in the fifth read, 2026-11-17 (line 169), which is what the Notes cite. Smallest rewrite: change "fourth" to "fifth" in the Why.
