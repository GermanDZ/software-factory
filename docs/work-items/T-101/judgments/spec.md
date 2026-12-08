---
judge: spec
verdict: pass
sha: af3a3482bd2d51641cfd5d141c31e52e4529f2ae
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 are each a command's stdout, JSON field or exit code on a fixture adapter, with literals to match (`product: {dir: docs/product}`, `.claude/factory.yml`, `docs/study-design-<date>`, `opus`/`high`, `$7.00`, `sonnet`, no cap) |
| 2 one session's worth | yes | two outputs of `journeys` and one help text in `cmd/factory/internal/cli/journeys.go` and `cli.go`, tested beside T-077's and T-078's tests |
| 3 scope in and out | yes | Scope names what changes and what stays (product declared, what study-design does, exit codes, status, other helps), and the T-077 AC-6 test it updates |
| 4 no open call | yes | Notes draft the calls: no dollar estimate, adapter-free `--help`, stdout with exit 0, usage line kept for wrong calls, F-16 overlap |
| 5 within the vision | yes | guidance output for the M4 study's owner journey; no scope or measure changes |

## Findings

None. The cited code holds: `notDeclared` at `journeys.go:16`, `ErrNoProduct` and the branch `docs/study-design-<day>` at `internal/runner/studydesign.go:20,53`, the cap at `runner.go:1385-1386`, `opus`/`high` at `steps/study-design.md:6-7`, and BUG-014's adapter-free help at `cli.go:122-129`.
