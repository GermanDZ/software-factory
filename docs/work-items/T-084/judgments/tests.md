---
judge: tests
verdict: pass
sha: 6f50cee6bb472ddf61302a4e9a12a27ca778afd5
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261129093951-989f28a42de1
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/prtest/template_docs_test.go:12` (`TestPRTemplateUnderDocs`, "T-084 AC-1: …") | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 1.956s`; evidence: pass, On base red (fails: a failed assertion, not a build error) |
| smoke | `make smoke` | `smoke: pass` |

AC-1's test runs `factory pr` in-process on a real clone whose head holds the template only at `docs/PULL_REQUEST_TEMPLATE.md` (the default `.github/pull_request_template.md` removed and committed), and reads the body the fake `gh` received: the template's marker and comment come from the file, not from anything `pr` echoes, and the Not checked line naming that path is produced by `pr`. It then runs `factory brief T-1 --step sf-ship` and finds the new path in the list of places. On the base both assertions fail, since `templatePaths` lacked the path and the step did not name it. The lowercase `docs/pull_request_template.md` was already in both lists.

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `skills/sf-ship/SKILL.md` changes with `steps/ship.md`, and `go test ./steps` passes (no drift); no new `{{` or judgment bullets |
| R-3 | held: the test is in `prtest` (pr's group), calls `t.Parallel()` first, and adds no helper of its own |
| R-4 | held: the change to `internal/tools/pr.go` is one slice literal; no `os.Stdout`, `os.Getenv` or bare `exec.Command` |

Docs: the development view's `factory pr` row and its Tools test list name the change and the new test. No decision is edited. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- no findings
