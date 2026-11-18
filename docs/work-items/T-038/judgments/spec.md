---
judge: spec
verdict: fail
sha: cc17a304da7f609027e247a4230359877a2845b0
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2, AC-3, AC-4, AC-5 |
| 2 one session's worth | no | kind: chore, AC-4 |
| 3 scope in and out | yes | |
| 4 no open call | no | Notes, owner questions (scope, safety); AC-5 |
| 5 within the vision | yes | D-084 §1 already adds bugbunny-sim to the measure |

## Findings

- 1 testable from outside, AC-1 to AC-4: each is an outcome in another repository (GermanDZ/bugbunny-sim's pull request, its worktree, its `factory/gate` status, its `.git/factory/runs.jsonl`, which is local and not in git), and docs/process.md §2 needs every `AC-n` of a done item named by a test here that reaches the system; no test in `make check` can reach a private repository's forge, a local checkout at `/Users/germandz/personal-code/gps/bugbunny-sim` or that repository's run log, and none of them is feel, visuals or hardware, so `[tried]` (D-085) does not fit. Smallest rewrite: keep here only criteria this repository's tests reach (the vision row, and each `steps/adopt.md` fix the run shows is needed, stated as what the rendered adopt brief says, named by a test on the rendered step), and move the real-run outcomes to the item D-084 §3 says this repository files for the person-started run, written as that run's evidence (a file the run commits, e.g. `docs/work-items/T-038/pilot.md` with the adoption PR's URL, its `factory/gate` status at head, and the run-log lines), with the criterion naming what a test can check of that record against the forge, or say plainly the item is a chore with no `acceptance:` and its outcome recorded in Notes.
- 1 testable from outside, AC-1 and AC-3: each holds several outcomes (AC-1: the PR opened, four adapter commands, the worktree gate, two `commands.test` dispatches, smoke; AC-3: the person's queue, `read_first`, `merge: self`, the `CLAUDE.md` note); split each into one outcome per `AC-n`.
- 1 testable from outside, AC-2: "an item for each open milestone and track row" leaves the expected set to the reader of docs/07; name the rows that must become items (and the decisions that must become files, and the open decisions that must be in the queue) by their docs/07 ids, so a check can compare lists rather than re-judge docs/07.
- 1 testable from outside, AC-5: "`factory status` run against bugbunny-sim's `origin/main` reads its items with no parse error" is a run in another repository; move it with AC-1 to AC-4. The first half (the vision row) is testable here and stays.
- 2 one session's worth, kind: chore / AC-4: `.claude/factory.yml` has `skip_plan_kinds: [bug, chore]`, so no plan splits this, yet the work spans a person starting `factory adopt` (D-084 §3), the owner merging the adoption PR under bugbunny-sim's rule (Notes), an unbounded fix-`steps/adopt.md`-and-re-run loop, a person starting `factory run` there, and pacing waits until a GPX item merges; no one session can finish it. Smallest rewrite: split AC-4 (the pilot run to a merged GPX item) into its own item with `depends_on: [T-038]`, and either keep this item to the adoption alone or change `kind:` to `feature` so a plan stages it around the person's starts.
- 4 no open call, Notes "Owner question (scope)": D-084 (accepted, 2026-11-18) already settles it: bugbunny-sim joins the measure, M2 stays, and the item asking for the run is this repository's to file; the item does not cite D-084 and still reads as an open question, and as a chore it never reaches the questions judge the note counts on. Rewrite the note as answered, citing D-084 §1 and §3, and add D-084 to the body.
- 4 no open call, Notes "Owner question (safety)": D-084 §3 reserves only the `factory adopt` start for a person; who starts `factory run` in bugbunny-sim after adoption, and that it spends bugbunny-sim's budgets, is not recorded. Rewrite it as a draft decision (agent's choice, proposed): a person starts `factory run` there (D-054 §2 case 3), the build session prepares and checks only, and the item waits as needs-person meanwhile.
- 4 no open call, AC-5: D-084 §2 gives the vision edit to T-036's ship, with a fallback of a `docs(T-036)` commit by the next session that sees the row unchanged (it is unchanged on `origin/main`), and words bugbunny-sim as a target until adopted; AC-5 assigns the same edit to this item under a different wording ("running on the factory"). Rewrite AC-5 to state the row as D-084 §1 words it ("this one, then kaze-webapp, studiolo and bugbunny-sim") and note in Scope that the edit is D-084 §2's fallback, made here.
