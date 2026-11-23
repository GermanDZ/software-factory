---
judge: tests
verdict: pass
sha: 5aa00e90432f514e3ab98416707fe8f0fb5c5d11
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123094315-a2e65f57a890
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/strayfiles_test.go:71` (`TestBackupIgnoreRules/BUG-022 AC-1`) | `ok  github.com/GermanDZ/software-factory/tools/process 0.375s`; On base: red, `git check-ignore … exit status 1` (the base's `.gitignore` has no rule) |
| AC-2 | `tools/process/strayfiles_test.go:106` (`TestStrayBackups/BUG-022 AC-2`) | `ok  github.com/GermanDZ/software-factory/tools/process 0.375s`; On base: the package is red through AC-1 and AC-3, and this test itself passes there, since the check it proves is the test file's own `strayBackups`, which the overlay brings: the base had no such check at all, which is the behaviour the criterion adds. It reaches real git trees (a temp repository tracking `development-view.md-e`, paths with a space and `é`, and 9153f8e's own tree) and asserts the error the code built from `git ls-files -z` |
| AC-3 | `tools/process/strayfiles_test.go:184` (`TestSedGotcha/BUG-022 AC-3`) | `ok  github.com/GermanDZ/software-factory/tools/process 0.375s`; On base: red, `no bullet under ## Working in this checkout names …` |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: `tools/process/strayfiles_test.go:1` changes a `checks:` path with no decision naming it (d0ce392) | fixed in 79bd877: D-139 names `tools/process/strayfiles_test.go` and why it sits among the checks (a repository test, not an engine check, D-001/D-005); it reads `accepted` by the owner judge (5aa00e9, `docs/decisions/judgments/D-139.md`), and its reasons hold |
| Nit: `strings.Fields` on `git ls-files` splits a path with a space (d0ce392) | fixed in 79bd877: `ls-files -z` split on NUL (`nulPaths`), with a test over `my notes.md-e` and `café.md.bak` |
| Not checked: `.gitignore`'s `*-e` ignores any new path ending in `-e` (ship-notes) | left: no commit since changed `.gitignore` |

## Findings

- no findings
