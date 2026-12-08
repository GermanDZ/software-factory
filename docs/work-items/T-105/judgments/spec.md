---
judge: spec
verdict: pass
sha: aa9a62b09c1827489be3eaa7fb24a88bcd89d92a
step_hash: 39a04210de02
release: v0.3.1-0.20261207194354-85fbe4c7f511
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 are each a command's exit code and stdout/stderr, or the fake plugin's record and the absence of a worktree, branch or commit; AC-1's tool list matches `builtIns` (`internal/tools/registry.go:128`) and the test reads names from `cli.Commands` and the registry |
| 2 one session's worth | yes | help text in `cmd/factory/internal/cli/cli.go`, a `Summary` on `tools.Args` and one help short-cut before `tools.Run`; tests extend `TestHelpFlags` |
| 3 scope in and out | yes | Scope lists what is in and leaves out T-099's plugin note, manuals and man pages, wrong-call stderr, and override or path-tool help beyond the built-in's |
| 4 no open call | yes | Notes draft four agent's-choice decisions: where the sentences live, overrides answering with the built-in's help, bare usage on wrong calls, chore without a plan |
| 5 within the vision | yes | the engine's CLI is in `docs/vision.md`'s scope; nothing it adds judges or gates |

## Findings

None.
