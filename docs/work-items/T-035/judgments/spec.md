---
judge: spec
verdict: fail
sha: c6b75d7ba3b4909fa9f139a4abdd2101da327103
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-3 |
| 2 one session's worth | yes | a plan can stage the graph, the brief and runner, then the adapter and docs switch |
| 3 scope in and out | no | Scope: the owner judge's own `docs/D-NNN-judge` pull requests |
| 4 no open call | no | AC-2, Scope, Notes |
| 5 within the vision | no | Scope: vision "Who it is for" |

## Findings

- 1 testable from outside, AC-1: "a session run from `factory step <ID>` leaves the pull request merged" is a model's behaviour, which no test reaches except with a fake session that proves nothing; split it into what the factory controls: (a) under `merge: self` the ship brief for a green shipped item tells the session to merge that pull request with `gh pr merge --merge`, and the runner's `session.allowed_tools` and `--allow-cmd gh` safe list let `gh pr merge` run; (b) once the forge reads the pull request merged, `factory status` reads the item `done` from the base. Keep the next-step part (sf-ship, not merge) as its own criterion.
- 1 testable from outside, AC-3: "`factory run` merges one of them" and "its pull request merges only with a `factory/gate` `success` at a head that contains the first merge" again state a session's acts; restate from the engine's side: with two green shipped items on one base tip, `factory run` starts a ship session for one, re-reads the base before picking again, and after the base moves the other reads next `sf-ship` with its gate-behind count in `factory status`, and its ship brief says to merge the base and run the gate again before merging. "No two merges come from one run at once" holds already (the runner is sequential, `internal/runner/runner.go` `Run`); say it as "starts no second session while one runs" or drop it.
- 4 no open call, AC-2: a decision the pull request adds exists only on the item's branch, but the owner judge's rows, currency and verdicts are keyed to the base's blob of a decision on the base (`internal/state/decisions.go` `decisionOf`, `NextReady`'s `decisionRows`), and `sf-judge-owner`'s brief judges a decision row, not an item; state in the item (a criterion or a drafted decision in Notes) which ref and blob the judge is given, where its verdict file goes (the item's branch, `docs/decisions/judgments/D-NNN.md`, is the natural place), and what the `sf-judge-owner` session run with the item's id judges. Drop "on the base" from "once the verdict is on the base or the branch", since a branch-only decision cannot have a base verdict.
- 3 scope in and out, Scope: under `merge: self` a judged decision row still reads next `merge` (`internal/state/state.go` `nextStep`, `Judged: "merge"`), so every owner-judge verdict branch `docs/D-NNN-judge` would still wait for a person, the stop D-054 §6 removes; the Notes put filing and plan pull requests out of scope but say nothing of these; say whether merging judged decision pull requests is in this item (then add a criterion) or a named follow-up (then list it under "Not in scope").
- 4 no open call, Scope and AC-1: under `merge: self` the item does not say what a shipped pull request that is a draft, or whose head carries no `factory/gate` `success`, reads next; today it reads `merge`, a stop for a person; draft the call in Notes (for example: next `sf-ship`, which runs the gate again and leaves it a draft if still red) and name it in a criterion.
- 4 no open call, Scope: "updates ... its measure 'Owner time from a pull request opening to its merge'" does not say what the measure becomes (dropped, renamed to time from opening to merge with no owner, or kept for `merge: owner` repositories); draft the new row in Notes so the build does not choose it.
- 5 within the vision, Scope: `docs/vision.md` "Who it is for" says the owner wants "To keep the merge decision", which `merge: self` on this repository contradicts; D-054 (accepted) already makes the call, so add that line to the list the switch commit updates, next to the M1 line and the measure.
