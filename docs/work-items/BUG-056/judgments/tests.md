---
judge: tests
verdict: pass
sha: 64b4114cb4875fffa6dc1a8d8b67d4d7f16acc26
step_hash: 5def8a236b95
release: v0.4.2-0.20261229144027-5eb0b1b89a69
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `internal/testbin/writefile_test.go:33`, `:61`, `:99` | pass. On base: red (does not build), since the helper is new. To see the assertions themselves fail, the helper was replaced through `go test -overlay`: with no lock, both halves fail (`WriteFile returned (<nil>) while a fork was under way`; `a fork could begin while the helper had its file open`); with the lock let go before the open, the second half fails. Mutants 0/9: none of the nine is in `internal/testbin/writefile.go`, so the number says nothing about this criterion. |
| AC-2 | `tools/process/execwrites_test.go:189`, `:280` | pass. On base: red (does not build). Run in a scratch clone of the merge base c9c882a with only this test file added, it fails by its assertion, naming 129 places, among them `internal/runner/split_test.go:288: os.WriteFile with mode 0o755` and the `os.Chmod` form (`internal/dashboard/steer_test.go:27`). The seeded example's expected lines come from its markers and the named ones from the parser. Mutants 5/9. |
| AC-3 | `internal/testbin/writefile_linux_test.go` | left to a person's try. The mark holds: only Linux refuses the exec, and the gate runs on a Mac. `GOOS=linux go vet ./internal/testbin ./tools/process` is clean; the test was not run here. |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

No earlier tests verdict is on the branch; these are the lines in `ship-notes.md`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| The race and its fix were not run on Linux (ee1fecc) | left: AC-3 is that try |
| `copyTree` in `internal/gitfixture/built.go` copies with `os.CopyFS`, no lock (ee1fecc) | left: no commit since changed the file, and D-267 names the limit |
| `tools/judgeeval/evalcase/prepare.go:60` copies files with their modes (ee1fecc) | left: no commit since changed the file |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: no new test file under `cmd/factory`; the shared helper is `factorytest.ToolsWrite`, aliased in `sessiontest` |
| R-4 | held: no non-test file under the rule's paths changed |

## Other checks

| Check | Result |
|-------|--------|
| Paths under `checks:` | D-267 names `tools/process/`, `tools/smoke/` and `tools/stage/`; in the existing files there only the write call and its import changed |
| Decisions | D-267 and its verdict are added; no other decision is edited |
| Docs | `development-view.md` and `gotchas.md` are updated |
| Item status | `in-progress`, no more than the tests show |

## Findings

- Nit: tools/process/execwrites_test.go:147: only os.WriteFile and os.Chmod are read, so a program written with os.OpenFile or os.Create, or made executable by a file's own Chmod, would not be named; AC-2 asks for the two forms only and a grep found no test code that does it today; a sentence in D-267's limits or the test's comment would say so
