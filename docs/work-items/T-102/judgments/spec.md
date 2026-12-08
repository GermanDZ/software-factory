---
judge: spec
verdict: pass
sha: cac3cc446f76557e4dc723d50d44c6b50eb57b0d
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 are a command's stdout and exit code on fixture repositories, the footer's exact text given |
| 2 one session's worth | yes | one footer and one help text in the status command, tested beside `cmd/factory/statustest` |
| 3 scope in and out | yes | Scope names what changes and what does not (`--all`, `--base`, `--json`, decision rows, roadmap, dashboard, other helps) |
| 4 no open call | yes | the states counted and their order, stdout vs JSON, and how done items are counted are drafted in Notes |
| 5 within the vision | yes | serves the "what is in flight, one command" measure; adds no git or forge call |

## Notes

The Why's line numbers in `cmd/factory/internal/cli/cli.go` have drifted by about 25 lines (the status case is at 498, the usage at 603); the code they describe is as stated, so this is no finding.
