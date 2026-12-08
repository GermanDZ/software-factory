---
judge: tests
verdict: pass
sha: 534a256593c971d6682ed87094645ed96477d7a2
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207194354-85fbe4c7f511
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/help_test.go:258` `TestHelpSays/T-105 AC-1` (built binary, names from `cli.Commands` and `tools.BuiltIns()`; on base: does not build, and the base's `factory --help` is one `\|`-joined line with no sentence, so the assertion would fail) | `ok github.com/GermanDZ/software-factory/cmd/factory 3.923s` |
| AC-2 | `cmd/factory/help_test.go:297` `TestHelpSays/T-105 AC-2` (every command × each flag, usage then `Summaries` sentence, `h.untouched`; on base: does not build, and the base prints the usage alone and the version for `version --help`) | `ok github.com/GermanDZ/software-factory/cmd/factory 3.923s` |
| AC-3 | `cmd/factory/help_test.go:308` and `:341` `TestHelpSays/T-105 AC-3` (refs, worktrees and status unchanged; an override's script never runs; on base: does not build, and the base answers `"--help" is not a work item id`) | `ok github.com/GermanDZ/software-factory/cmd/factory 3.923s` |
| AC-4 | `cmd/factory/help_test.go:361` `TestHelpSays/T-105 AC-4`, with BUG-014's cases in `TestHelpFlags` | `ok github.com/GermanDZ/software-factory/cmd/factory 3.923s`; on base the test does not build; the criterion describes base behaviour (a wrong call exits 1 with its usage on stderr), so a green there would be expected |
| smoke | `make smoke` | `smoke: pass` |

The whole of `./cmd/factory/...`, `./internal/tools/...` and `./tools/process/...` passes at this head.

## Earlier findings

No earlier tests verdict on this branch. The lines `ship-notes.md` leaves under `## Not checked`, all written in b9732b6, with no commit since that changes a file they name:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Pre-existing: `factory overrule D-12 --help` records an overrule whose call is "--help" (b9732b6) | left |
| Pre-existing: a help flag after a tool's other arguments is read as an argument (`factory new item --help`, `factory new item T-9 --help`) (b9732b6) | left |
| Pre-existing: a wrong call to `sweep` prints `(usage: factory sweep )` with a stray space (b9732b6) | left |
| Nit: `factory hello --help` for a non-built-in tool answers only after the adapter and engine are read (b9732b6) | left |
| Nit: `factory version foo` still prints the release and exits 0 (b9732b6) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the new tests sit in `help_test.go`, the one file the gotcha keeps in `package main`, and `TestHelpSays` calls `t.Parallel()` first; see the Nit on helper names |
| R-4 | held: `help.go`, `cli.go` and `registry.go` print only on `p.stdout` and the strings they return; the diff adds no `os.Stdout`, `os.Getenv` or `exec.Command` |

Docs: `development-view.md` rows for `cmd/factory/internal/cli`, `internal/tools` and the help flags say what the help now prints; `scenarios/T-105.md` was added; D-186 is a new decision, judged by the owner judge; `gotchas.md` gains a line appended. No decision was edited in place.

## Findings

- Nit: cmd/factory/help_test.go:229-388: the new helpers `summaryOf`, `toolUsage` and `exitCode` do not carry the file's `help` prefix as R-3 asks (`exitCode` in particular is a generic name that another file of `package main` could declare); rename them `helpSummary`, `helpToolUsage`, `helpExitCode`.
