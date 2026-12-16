---
judge: spec
verdict: pass
sha: f748a08cb19ec0d5001c057bd4a21d05e366af19
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 a command's file and commit; AC-2 `factory state`'s notes under the headings refutedNotes prints (internal/state/state.go:1776, :1785), for a fixed answer; AC-3 the item's state and the pushed branch under `factory step`; AC-4 the exit code, the message and no file |
| 2 one session's worth | yes | one tool, the tests judge step's `after:` (the hook exists: steps/judge-spec.md:10 `after: [push]`) and its text; a plan can stage the tool (AC-1, AC-2, AC-4) before the runner (AC-3) |
| 3 scope in and out | yes | Scope names the tool, `after: [verdict, push]` and the step's text, keeps the file's form, and leaves out the spec, questions, owner and merge judges and signing |
| 4 no open call | yes | the earlier findings are drafted in Notes: the answer's `body`, pushing after the judge, and where the tool reads sha, step_hash, release, model and effort; the answer's carrier (a removed file, or the final message) is drafted with the plan's fallback |
| 5 within the vision | yes | design.md's tool table names `verdict <ID> <judge>` (docs/design.md:130); the vision's known parts done by tools |

## Findings

None.
