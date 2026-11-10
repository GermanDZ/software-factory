---
judge: tests
verdict: pass
sha: 17eeca869fe1ccf57975bf608c3014902aca3d70
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/readfirst_test.go:58` (TestReadFirstByStep, real binary on a temp clone) | `ok github.com/GermanDZ/software-factory/cmd/factory 4.521s`; on base: red (fails) |
| AC-2 | `cmd/factory/readfirst_test.go:95` (TestReadFirstSections) | `ok github.com/GermanDZ/software-factory/cmd/factory 4.521s`; on base: red (fails) |
| AC-3 | `cmd/factory/readfirst_test.go:187` (TestReadsByPlan) | `ok github.com/GermanDZ/software-factory/cmd/factory 4.521s`; on base: red (fails) |
| AC-4 | `cmd/factory/readfirst_test.go:159` (TestReadsByItem) | `ok github.com/GermanDZ/software-factory/cmd/factory 4.521s`; on base: red (fails) |
| AC-5 | `tools/process/readfirst_test.go:41` (TestReadFirstSets, the real `.claude/factory.yml` and docs: build 11,388 bytes against 42,914) | `ok github.com/GermanDZ/software-factory/tools/process 0.143s`; on base: red (does not build), and the assertion would fail too: the base's list adapter gives build all four whole files, so after equals before |

Notes: AC-1 to AC-4 go through the real binary's `--json brief` on a temp clone and assert on the brief's text and parts, which the code renders, not on echoed fixtures. They check that the parts still tile the brief, that sections outside the named heading and fenced pseudo-headings stay out, that slug and text matching both work, and that missing entries show as missing with exit 0. No decision log was edited: D-027 is new and proposed, and it supersedes D-008 §2 (for steps after the plan) and §3 without touching D-008. process.md §1 and §4, CLAUDE.md, the architecture README, the logical view, the scenarios and the development view are updated in the same branch. The item's status is `in-progress`, which claims nothing beyond the tests. The plan names every AC-n in a stage, cites facts with file:line, and every `## Read first` entry resolves to a heading in the tree.

## Findings

- no findings
