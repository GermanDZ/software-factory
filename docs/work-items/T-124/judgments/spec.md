---
judge: spec
verdict: pass
sha: fb778008b14f7c7b2a8dd7411665832bbf8f19df
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 (a fake `claude` printing two tool calls, then the kept file and the run log line), AC-2 (the run log line's cost, turns and tokens), AC-3 (old files under `sessions/` gone after `factory run`, and its output) |
| 2 one session's worth | yes | one call site (`internal/runner/runner.go:1620`, the args; `:1669`-`:1671`, the kept files), one adapter field beside `session:`'s others (`internal/adapter/adapter.go:513`), one prune at `factory run`'s start |
| 3 scope in and out | yes | `## Scope`: the stream format, the kept file, the run log field, the pruning and `session.keep_days`; sending traces anywhere left out |
| 4 no open call | yes | the flags and their check against `claude --help` are in Notes; the default (30) is in AC-3; the field's name and the age's measure are the build's to write into the logical view, which Scope names |
| 5 within the vision | yes | the runner and the run log are in scope; nothing is sent outside the repository's `.git` |

## Notes for the build

The Why's line numbers (`runner.go:1381`, `:1427`) are stale on this base; the call is at `internal/runner/runner.go:1620` and the kept output at `:1669`-`:1671`. The prompt files (`<name>.prompt.md`) sit beside the outputs, and "kept session files" in AC-3 reads as both.
