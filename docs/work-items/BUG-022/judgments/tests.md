---
judge: tests
verdict: fail
sha: d0ce3920eea422255b0ac5ea956bd259830b6db6
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123094315-a2e65f57a890
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/strayfiles_test.go:65` `TestBackupIgnoreRules/BUG-022 AC-1: .gitignore ignores sed's -e and .bak backups and no tracked file` | `--- PASS: TestBackupIgnoreRules (0.03s)`; `ok github.com/GermanDZ/software-factory/tools/process 0.371s`. On base: red, which is real here: the base's `.gitignore` has no `*-e`/`*.bak` rule, so `git check-ignore --no-index` exits 1. The test runs the real `git check-ignore` and `ls-files -ci --exclude-standard` against the checkout's own `.gitignore`. |
| AC-2 | `tools/process/strayfiles_test.go:100` `TestStrayBackups/BUG-022 AC-2: the check names a tracked backup of a tracked file and nothing else` | `--- PASS: TestStrayBackups (0.08s)`. On base: red, but only because the package's other tests (AC-1, AC-3) fail beside it. The check itself is test code in this file, so this test would pass on the base's code too. That is expected: the criterion describes the check, not engine behaviour. The test reaches real git: a temp repository tracking `docs/architecture/development-view.md-e` fails naming it, the repository's own `ls-files` reports nothing, and 9153f8e's real tree yields exactly that path. Deleting the stem lookup in `strayBackups` breaks the `make-e`, `a.md-e`-alone and `d/a.md`/`a.md-e` cases. |
| AC-3 | `tools/process/strayfiles_test.go:159` `TestSedGotcha/BUG-022 AC-3: docs/gotchas.md warns of sed -i -e under Working in this checkout` | `--- PASS: TestSedGotcha (0.00s)`. On base: red, because there is no bullet (`strayfiles_test.go:179`). The test reads the real `docs/gotchas.md` and searches only that section. The bullet at `docs/gotchas.md:51` names `sed -i -e`, macOS, `<file>-e` beside the file, `sed -i ''` and an editor tool. |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: `.gitignore`'s `*-e` ignores any new path ending in `-e`, not only sed backups (d0ce392) | left: no commit since that round changed `.gitignore` |

## Findings

- Important: tools/process/strayfiles_test.go:1: the branch adds this file under the adapter's `checks:` entry `tools/process/`, and no decision on the branch names it (D-117 §4, §6: "a branch that changes a listed path needs a decision that names it, or the tests judge fails it"); the item's Notes record the choice as "agent's choice" but are not a decision; smallest fix: add a `proposed` decision naming `tools/process/strayfiles_test.go` and why a repository test of tracked files and `.gitignore` belongs among the checks (D-001/D-005: the rule is a repository test, not an engine check).
- Nit: tools/process/strayfiles_test.go:48: `strings.Fields` on `git ls-files` output splits a tracked path holding a space (and `ls-files` quotes non-ASCII paths), so such a backup's path would be read wrong; `git ls-files -z` split on NUL reads every path as written.
