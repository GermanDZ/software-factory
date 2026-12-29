---
judge: spec
verdict: pass
sha: 932ab98c691e45118884f1c04f8980e69388f707
step_hash: 95d10e9d3084
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-3 read the rendered steps, which are what a session is handed; AC-2 reads the shipped agent file; AC-4 reads the adapter file |
| 2 one session's worth | yes | passages of three steps and one agent, the regenerated skills, one adapter line and the docs that describe them |
| 3 scope in and out | yes | Scope names the files; Not in scope names what the gate and evidence run, smoke and verify, investigation runs, model and effort, and the engine |
| 4 no open call | yes | Notes draft the three calls: when the judge runs a test itself, the clean merge under the runner, and `commands.fast` |
| 5 within the vision | yes | the step library and this repository's adapter are in scope; the engine gains no check, and the gate stays whole |

## Findings

None.

Notes for the build, not findings:

1. The third draft decision says the build step tells a session to run the six command-test packages when its change reaches a factory command. No criterion covers it and `steps/build.md:160` does not say it today. That step is rendered for every repository, so keep the package names out of it: name them in `docs/process.md` §3, which this repository's build brief copies.
2. `steps/judge-tests.md` carries the agent's rubric word for word, and a test in `steps/steps_test.go` (from line 255) holds the two together: change point 5 in both.
3. The note the item cites in `internal/tools/evidence.go` is worded about the `On base` column only. The head's `Result` has the same limit, since it runs the same lines, and a skipped Go test reads `pass` there: the step's text has to say so itself.
4. The `commands.fast` decision replaces D-105 §3's "unchanged", so it names that section under Supersedes.
