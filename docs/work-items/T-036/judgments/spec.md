---
judge: spec
verdict: fail
sha: 97dac7f04b6444030cc02bfcc9e12492eac3d8ff
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4 |
| 2 one session's worth | yes | the Notes' size line splits it into AC-1, AC-2, AC-5 and AC-3, AC-4 |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-2 ("each script they name"); Notes, routing |
| 5 within the vision | yes | M2 adoption; the bugbunny-sim measure is a drafted decision the owner judge takes (D-054 §2) |

The earlier findings are answered: `--base` and `adopt --brief` are named outside forms, the gate check reads `commands.gate`, the brief's text carries what a fake session cannot show, and the `commands.worktree` contract, the vision measure, privacy and safety are drafted decisions.

## Findings

- 1 testable from outside, AC-4: "the item carrying the question with the state and next step the engine already gives it" passes whatever the engine prints, so no test of it can fail; and the engine reads owner questions only from `plan.md`'s "Owner questions" (`openQuestions`, `internal/state/state.go:1336`) and routes an item to `needs-owner` only through a questions or spec verdict `owner` (`owner`, `internal/state/state.go:1515`), so a question in an item's Notes is routed by nothing until the spec judge reads it. State the state and next step the test expects, e.g. "lists the item with next `sf-judge-spec`, whose rubric keeps an outside-repository question for the owner", or drop the item half and keep only the proposed decision's row (next `sf-judge-owner`).
- 4 no open call, Notes "Routing": "outside-repository actions are owner questions in item Notes or proposed decisions, which the owner judge reads (T-031)" is true for proposed decisions only; for a question in Notes the path is the spec judge's `owner` verdict, then the owner judge, then `needs-person` where D-054 §2 requires it. Write that path in the note so the build and the adopt step's text do not reopen how a Notes question reaches the owner judge.
- 4 no open call, AC-2: "each script they name exists on the branch" leaves the build to decide what in a command string is a script (`make check`, `go test {paths}` and `./scripts/gate.sh` name different things); say which, e.g. "each command's first word that is a relative path (contains `/`) is a file on the branch", or have AC-3's brief require each command to be `scripts/<name>` and check that file.
