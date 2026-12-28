---
judge: tests
verdict: pass
sha: 215a02a82ebb58534ca6affcdd2988cb852af27b
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/process/checkworkflow_test.go:87` (the real `check.yml` has no problem) and `:94` (ten copies of it, each with one condition broken, each reported) | pass at the head; red on the base, by failure and not by build. The base's `on: workflow_dispatch` is a scalar, so there the red is a decode error rather than a named condition; the cases at `:94` show that the trigger, branch, ignored path, command and time limit assertions each fail alone. The test reads the file from disk, not a value it supplies. Mutants 0/0: the branch changes no Go line outside tests |
| AC-2 [tried] | none, waiting for a try | not judged; the mark is right, since only GitHub after the merge can show a run on a merge commit |
| smoke | `make smoke` | `smoke: pass` |

## Other checks

| Check | Result |
|-------|--------|
| Changes under `checks:` | `.github/workflows/check.yml`, `tools/process/checkworkflow_test.go` and `tools/process/process_test.go` are explained by D-256, which names the workflow, both test files and `tools/process/`. The trigger check removed from the T-022 AC-4 test required `workflow_dispatch` alone, which D-256 supersedes; the new test holds the new triggers more strictly, and what T-022 AC-4 holds of process.md §5 and §9 stays |
| Decision log | D-256 is added and accepted by the owner judge. D-022 gains only a `Superseded in part by` line, naming the sentence and its echo; its text is unchanged |
| Docs | `docs/process.md`, `docs/landscape.md`, the development view and the physical view say what the workflow now does; a search of the living docs found no line still saying it runs by hand only |
| Item status | `in-progress`, no more than the tests show |
| Review rules | the brief carries none for this diff, and no glob in `docs/review.md` matches a changed path |

## Findings

- Nit: tools/process/checkworkflow_test.go:68: the test refuses an `if` on the job or the step but does not read `continue-on-error`, so a workflow whose failing `make check` reports green would still pass it; the file has no such key today and AC-1 does not ask for it; read `continue-on-error` beside `if` if the test is touched again
