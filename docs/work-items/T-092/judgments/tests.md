---
judge: tests
verdict: pass
sha: b850a9c6073c5964328c6d1549447d0d021cf849
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261206131317-2080dfd5f890
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/decisions_test.go:102` `TestDecisions` "T-092 AC-1: …" (runs `factory decisions` in-process on a cloned fixture with dated verdict commits); on base: red (fails), `unknown command "decisions"` | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 0.705s` |
| AC-2 | `cmd/factory/statustest/decisions_test.go:112` "T-092 AC-2: …" (`--since` 2026-11-20, -19 exclusive, -18, -30 empty with exit 0; `20-11-2026`, `yesterday`, `2026-11-31` exit non-zero with the usage on stderr); on base: red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 0.705s` |
| AC-3 | `cmd/factory/statustest/decisions_test.go:141` "T-092 AC-3: …" (decodes objects with exactly `id`, `title`, `verdict`, `date`, own and global `--json`, `[]` when none); on base: red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 0.705s` |
| AC-4 | `internal/dashboard/judged_test.go:55` `TestDashboardJudged` "T-092 AC-4: …" (over `Server.Handler()`: `/api/state` D-2, D-3, D-1 by date, not id, then T-1 undated and untitled; `?since=` cuts decisions only; the person queue keeps D-1's reasons; page tables in order; 400 on a bad date); on base: red (fails), verdicts undated and in id order | `ok  github.com/GermanDZ/software-factory/internal/dashboard 11.599s` |
| smoke | `make smoke` | `smoke: pass` |

Also run: `go test -count=1 ./internal/state ./cmd/factory` ok (the help test sees the `decisions` usage). By hand on this repository: `bin/factory --offline decisions` prints 126 lines; `--since 2026-11-30` lists December's calls newest first; `--since nope` prints the usage and exits 1.

Every criterion is red on the base with a failed assertion, not a build failure: the command does not exist there, and the dashboard's verdicts carry no date or title and come in id order.

## Earlier findings

No earlier tests verdict on this branch. The build's own `## Not checked` lines in `ship-notes.md` (written in d4a1359; no code commit since):

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `factory decisions` parses `--since` after the adapter and engine are loaded (d4a1359) | left |
| Nit: printed date is the commit's own-offset day while the order uses the instant (d4a1359) | left |
| Nit: `Engine.lastWrites` takes the first commit per path in git's default order (d4a1359) | left |
| The `Accepted by` fallback is reached only with no commit found; no shallow-clone test (d4a1359) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `decisions_test.go` sits in `statustest` (read-only commands), calls `t.Parallel()` at top and in each subtest, its helper `judgedRepo` is defined nowhere else |
| R-4 | held: `decisionsCmd` prints only on `p.stdout`; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added under `cmd/factory/internal/cli` |

Docs: the development view (package map, commands table), logical view (Owner verdict), process view (the dashboard), scenario `T-092.md`, gotchas and `CLAUDE.md` are updated with the change. D-168 to D-171 are new files, each with its owner verdict; no accepted decision is edited.

## Findings

- Nit: cmd/factory/statustest/decisions_test.go:73: the fixture's verdict dates run in the same order as the ids (D-1 oldest, D-3 newest), so AC-1's "newest first" also passes if `OwnerCalls` sorted by id alone (its tie rule); AC-4's test (D-2, D-3, D-1) catches that through the same reader, so nothing slips, but the command's test alone does not; date the verdicts out of id order (as `judgedDash` does).
