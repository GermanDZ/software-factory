---
judge: tests
verdict: pass
sha: d90ec0281e1bcfd37344166bf5df6812cf3efca4
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/help_test.go:129` `TestHelpFlags` "T-099 AC-1: …" (built binary from `plugBuild`, each of `-h`/`-help`/`--help`, `h.untouched` checks the fake claude's record, the run log and origin's heads); On base: red (fails) | `--- PASS: TestHelpFlags/T-099_AC-1:… (0.39s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 1.352s` |
| AC-2 | `cmd/factory/help_test.go:137` `TestHelpFlags` "T-099 AC-2: …" (also `adopt --brief --help` through the flag set; `h.untouched` checks no session and only `main` on origin); On base: red (fails) | `--- PASS: TestHelpFlags/T-099_AC-2:… (0.20s)` |
| AC-3 | `cmd/factory/help_test.go:151` `TestHelpFlags` "T-099 AC-3: …" (reads the `/plugin ` lines from the built binary's `--help`, then runs `step T-1` with `FACTORY_PLUGIN_DIR` stripped by `plugEnv`, the binary under a temp `bin/` with no plugin above it, an empty `CLAUDE_CODE_PLUGIN_CACHE_DIR`, and finds each line in the stderr error; no session started); On base: red (fails) | `--- PASS: TestHelpFlags/T-099_AC-3:… (0.26s)` |
| smoke | `make smoke` | `smoke: pass` |

Each test runs the real binary and asserts on its own stdout and stderr, not on values the test supplied; all three are red on the base (5b22b41), with failed assertions ("the help lacks …", "the help gives 0 install lines"), not a build failure. The install lines come from one list, `installCommands` (`cmd/factory/internal/cli/plugin.go:18`), read by `pluginNote` and `pluginDir`'s error. D-179 is a new decision file, judged by the owner judge (`docs/decisions/judgments/D-179.md`); no existing decision was edited. The development view's help row names `helpText`, `pluginNote` and `installCommands`, and scenario T-099 quotes the three tests. The item's `status` reads `in-progress`, which claims nothing beyond the tests.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held in substance: the tests are subtests of `TestHelpFlags` in `help_test.go`, the one file the gotcha keeps in `package main`, and `TestHelpFlags` calls `t.Parallel()` first; the new helper is named `pluginNote` rather than with the file's `help` prefix (Nit below) |
| R-4 | held: the changes in `cmd/factory/internal/cli/cli.go` and `plugin.go` print only on `p.stdout` and return errors; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added |

## Findings

- Nit: cmd/factory/help_test.go:223: the new test helper `pluginNote` does not carry the file's `help` prefix (`helpSetup`, `helpFix`) as R-3 asks, and shares its name with `cli.pluginNote`; rename it `helpPluginNote`.
