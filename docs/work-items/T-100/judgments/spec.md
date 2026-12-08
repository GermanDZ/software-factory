---
judge: spec
verdict: pass
sha: f8f96d9e9aaebf32d42f28c4a6c5a8454e7f919c
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3: stdout, stderr line, exit code and the `--json` `notes` array of `factory brief` on a fixture clone |
| 2 one session's worth | yes | one comparison beside `loadAdapter` (cli.go:626-644) feeding the existing `Brief.Notes` path (cli.go:521-540) |
| 3 scope in and out | yes | Scope: brief only; status, next, step, run, help text, `--base` and reading the working copy left out |
| 4 no open call | yes | Notes draft bytes vs parsed, unpushed commits, which ref is named, and where the check sits |
| 5 within the vision | yes | M4 product feedback, finding 2026-12-06/F-7; keeps D-001's read-the-base rule |

## Findings

None. The code the item cites matches: `loadAdapter` reads `--config`, then `adapter.FromBase` (origin's default branch, one hop to its base), then the checkout; `brief` prints each note as `factory: <note>` and exits 0. A checkout with no `.claude/factory.yml` while the remote holds one is not named; under the Scope's byte comparison it differs and gets the note, which the build may take as read.
