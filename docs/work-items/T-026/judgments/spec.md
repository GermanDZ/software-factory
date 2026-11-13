---
judge: spec
verdict: fail
sha: 3632b83cb049396d100db2d262441047458fc7ea
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-3 |
| 2 one session's worth | yes | a step, its skill, one command and its check, the size of T-003's `factory file` |
| 3 scope in and out | yes | Scope's last bullet |
| 4 no open call | no | Scope's output bullet, Notes |
| 5 within the vision | yes | step library, runner and run log are in scope; no schedule (D-019 §1) |

## Findings

- 1 testable from outside, AC-3: "a retrospective file dated that day on the base or on a pushed branch" is met by a file an earlier `factory retro` left the same day, so a second run whose session writes nothing reads as a success and the test cannot tell the two apart; rewrite as "succeeds only when, after a fetch, the engine reads a retrospective file dated that day that it did not read before the session ran, on the base or on the branch the step names", the before-and-after check `factory file` already makes (`runner.File`, `filed`).
- 4 no open call, Scope "Its output" and AC-3: where the retrospective file and the gotchas it writes land is not decided: pushed straight to the base (which goes around `merge: owner`) or on a pushed branch, and under what name, since a retrospective has no item id for the branch to carry and "a pushed branch" alone matches any branch; draft the call in Notes as "(agent's choice)", e.g. one `docs/retro-<date>` branch from the base holding the file and any `docs/gotchas.md` change, pushed for the owner to merge as sf-item's filing branch is, and name that branch in AC-3.
- 4 no open call, Scope "the item it filed through T-003's step": whether the retrospective session runs `factory file "<sentence>"` per finding (a nested `claude -p` session, with its own cost against which budget) or follows `steps/item.md`'s text itself in a worktree of its own is left open, and the plan or build would reopen it; draft it in Notes as "(agent's choice)" with the reason, and say whose budget a filing spends.
- 1 testable from outside, AC-2: "the rendered step" and "the run log's report" do not say where a test reads them, since a project step has no `factory brief` and `factory log` has a plain, `--raw` and `--json` form; rewrite as "The prompt `factory retro` gives its session holds the output of `factory log` and of `factory log --outcomes` for the repository, and a line saying which of them is empty when one is."
