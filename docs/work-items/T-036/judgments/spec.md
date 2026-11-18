---
judge: spec
verdict: fail
sha: f0ce5b1bad26353d4ba5643938d81054a0f1b84d
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-3, AC-4 |
| 2 one session's worth | yes | the Notes' size line splits it into two stages that each fit one |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-2, Notes (`commands.worktree`, vision measure) |
| 5 within the vision | yes | M2 adoption; the bugbunny-sim measure change is drafted, see point 4 |

## Findings

- 1 testable from outside, AC-2 and AC-4: "`factory status` read at the adopt branch's tip" names no command a test can run, because `factory status` takes only `[--all]` and reads the adapter's base (`cmd/factory/main.go:386`); name the outside form, e.g. "`factory status` run with the adapter's `base:` set to `origin/chore/adopt-factory`", or a new flag that AC-2 adds and states.
- 1 testable from outside, AC-2: "`factory gate` passes in a worktree of that branch" cannot be run as written, because `factory gate` takes an item `<ID>` or `--base` (`internal/tools/gate.go:33`) and the adopt branch has neither; say "the adapter's `commands.gate`, read from the branch's tip, exits 0 in that worktree", the way `gate --base` reads `commands["gate"]` at the tip (`internal/tools/basegate.go:49`).
- 1 testable from outside, AC-3: `factory brief --step adopt` takes no `<ID>`, but `brief` requires one (`factory brief <ID> [--step S]`), and `factory status --json` does not exist; name a command that exists or one this item adds (e.g. "`factory adopt --brief <repo>` prints the brief"), and replace `status --json` with "`factory status` at the branch (as in AC-2) prints no parse note for any item file".
- 1 testable from outside, AC-3: "the adopt branch holds … `test_globs` for every stack it found" is reachable only by a real, paid survey session, never by the fake session the runner tests use, and "every stack it found" has no outside oracle; split it: the brief names each thing the session writes (testable on the brief's text), and `factory adopt`'s check (AC-2) reports an adapter whose `commands` lack `gate`, `test`, `worktree` or `smoke`, or names a script missing from the branch. Move the quality of a real survey to the bugbunny-sim follow-up as its evidence.
- 1 testable from outside, AC-4: "routed to a person, so it shows in the person's queue (T-031 AC-5)" cites the wrong criterion (T-031 AC-5 is the decision brief; the queue is `needs-person`, T-031 AC-10), and an item reads `needs-person` only after the owner judge writes a `person` verdict, which the adopt session does not write; restate it as what the adopt session's output reaches by itself, e.g. "each outside action is an owner question in its item's Notes or a proposed decision, so `factory status` at the branch lists it with next `sf-judge-owner`", and drop "nothing in the session performs it", which no test can check of a real session (keep it as a brief instruction AC-3 names).
- 4 no open call, `commands.worktree`: the item adds the command but not its contract (what arguments it takes, whether it makes the worktree or only fills one that `git worktree add` made, its exit meaning) nor whether `factory claim` and the other steps run it after adoption; draft the contract in Notes as an agent's choice (e.g. "run in a worktree `git worktree add` just made, with the checkout's path as `{source}`; exit 0 when the worktree is ready") and say whether `claim` uses it, in scope or out.
- 4 no open call, Notes "Owner question" on the vision measure: under D-054 §2 a change to a success measure is the owner judge's, not a person's, yet the note leaves "the build adds bugbunny-sim to the measure" as a question; write it as a draft decision (agent's choice) the build files as `proposed`, or move it out of scope, so the build session does not reopen it. Do the same for the two privacy and safety notes: their recommendations keep everything on the machine and in the one pull request, so they can be draft decisions too.
