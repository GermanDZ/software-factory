---
judge: tests
verdict: pass
sha: 380dd00eee2344af172da08b56793bb8e51590ad
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/sessiontest/settings_test.go:79` `TestSessionSettings` "T-125 AC-1: …" | `--- PASS` (1.49s); `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 1.941s`; On base red (fails) |
| AC-2 | `cmd/factory/sessiontest/settings_test.go:95` `TestSessionSettings` "T-125 AC-2: …" | `--- PASS` (1.57s); same package line; On base red (fails) |
| AC-3 | `cmd/factory/sessiontest/settings_test.go:150` and `:162` `TestSessionSettings` "T-125 AC-3: …" (a file, and a link to `AGENTS.md`) | both `--- PASS` (1.57s, 1.58s); same package line; On base red: `--add-dir [], want one` |
| smoke | `make smoke` | `smoke: pass` |

Each test runs the built binary's `factory step T-1` on a real clone with a fake `claude` first on `PATH` and reads the arguments (and, for AC-3, the environment) the fake received; none asserts a value it handed in. The evidence's On base column is red for all three, a failed assertion, not a build failure. `internal/runner` and `tools/process` also pass (`ok … 89.930s`, `ok … 50.980s`).

Mutants: the one mutant (`err == nil` → `err != nil` around `filepath.Abs` in `runner.sessionSources`) survives, and is equivalent: every caller passes an absolute working directory (a worktree or `r.Root`), so `Abs` changes nothing. Every session path (`step`, `run`, `file`, `retro`, `adopt`, `inception`, `walk`, `study`, `study-design`) goes through `runner.claudeWith`, so `sessionSources` reaches all of them. The environment line uses `environ.Of`, which keeps the process's environment when none was set, as `exec` would.

## Earlier findings

No earlier tests verdict on this branch. These are the lines the build's review left under `## Not checked` in `ship-notes.md`. No commit since has changed what they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: dropping every setting source drops deny rules, hooks, `sandbox`, `autoMode` (7cff06a) | left: the item's scope chose it; written in D-216's consequences, follow-up named |
| Important: `apiKeyHelper` and settings `env` no longer reach a session (7cff06a) | left: written in D-216 |
| Important: under `dontAsk`/`default`, no way to allow `Edit`/`Write` (7cff06a) | left: written in D-216, a later item |
| Nit: allow rule in an interactively trusted directory not tried (7cff06a) | left: the criteria hold either way |
| Nit: a `CLAUDE.md` link or `@` import may name a file outside the worktree (7cff06a) | left: T-126's |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `settings_test.go` is in `sessiontest`, the session command group's package; it calls `t.Parallel()` at the top and in every subtest; its helpers (`settingsRepo`, `settingsArgs`, `flagArgs`, `settingSources`) and the `plug*` helpers it reuses come from the same package |
| R-4 | held: `internal/runner/runner.go` adds no `os.Stdout`, `os.Getenv` or bare `exec.Command`; the environment goes through `environ.Of` on the command's own `Env` |

The docs agree with the code: the physical view, development view, scenario `T-125.md` and gotchas all describe `--setting-sources ""`, `--strict-mcp-config` and `--add-dir`. D-216 is a new file, accepted by the owner judge. The item's `status: in-progress` claims nothing past the tests.

## Findings

- Nit: docs/decisions/D-216.md:1: the title still says `CLAUDE.md` "reaches it as a prompt file", the draft route (`--append-system-prompt-file`) that §2 rejected for `--add-dir` memory loading; when a later decision touches it, retitle it as "loads as memory through `--add-dir`"
