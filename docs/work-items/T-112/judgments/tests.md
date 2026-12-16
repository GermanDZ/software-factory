---
judge: tests
verdict: pass
sha: f3fdd7b07bbb00fe69aa6572ae3271f21000c571
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/verdict_test.go:59` (`TestVerdictTool/T-112 AC-1: …`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/claimtest 3.614s`; evidence: pass, On base red (fails): `factory: unknown command "verdict"`, `factory tools --json lists verdict as {…}, want built-in` |
| AC-2 | `cmd/factory/claimtest/verdict_test.go:131` | same run, `--- PASS`; On base red (fails), the base has no `verdict` command |
| AC-3 | `cmd/factory/sessiontest/verdict_test.go:44`, `:45` (`TestVerdictAfterTheJudge/T-112 AC-3: …` pass and fail answers) | `ok  github.com/GermanDZ/software-factory/cmd/factory/sessiontest 13.023s`; evidence: pass, On base red (fails): `T-1 built sf-judge-tests … no tests verdict at the branch's head`, head subject `work`, origin not moved, answer left in the worktree |
| AC-4 | `cmd/factory/claimtest/verdict_test.go:190` (four faults: no verdict, severity `Minor`, body `- x`, body `  * y`), `:217` (no answer on a built item) | same run, all `--- PASS`; On base red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Each test reaches the system: AC-1, AC-2 and AC-4 run `factory` in-process on a fixture with a bare origin, a claimed T-1 and its worktree, and read back what git holds (`git show HEAD:…/tests.md` through `items.Frontmatter`, the commit's subject, parent and file list, `factory --json state`). AC-1 compares `step_hash`, `release`, `model` and `effort` with what `factory --json brief T-1 --step judge-tests` reports, not with a constant. AC-3 runs the built binary's `factory step T-1` with a fake `claude` that writes only the answer, then reads `factory state`, the branch's commits, `git ls-remote origin` and the step's tool report. Every criterion is red on the base with a failed assertion, not a build error.

One run of `factory evidence T-112` (the first, on a loaded machine, more than ten minutes long) read AC-3 `fail` at the head; its head output was cut off, so its cause is not known. The second evidence run read it `pass`, and the package passed in 4 more runs and in 36 repeated runs of the test (`-count=8`, then `-count=10 -parallel 20` beside `internal/runner`'s tests). No shared path between the head and base runs was found (`factorytest.Main` builds into its own `MkdirTemp`). Recorded here as what was seen; not raised, since nothing reproduces it.

Other runs: `go test -count=1 ./steps/ ./internal/tools/ ./internal/runner/ ./internal/brief/ ./tools/judgeeval/ ./tools/process/` all `ok`.

## Earlier findings

No earlier tests verdict on this branch. The build's `ship-notes.md` left two lines under Not checked; `internal/tools/verdict.go` has not changed since they were written (173ac2d4 follows 5a2a88fc, the last code commit).

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important (left by choice): `factory verdict` writes a `fail` with no Important finding and a `pass` with Important ones (173ac2d4) | left: D-205 §3 keeps grading out of the tool (D-001); the step still says fail exactly when an Important finding stands |
| Pre-existing: after tools run git under a worktree's shared `.git/config` a session could edit (173ac2d4) | left: pre-existing for `push` and `gate`; `verdict` turns hooks off (`core.hooksPath=/dev/null`, `--no-verify`), tested at `verdict_test.go:245` |

## Checks changed

`steps/judge-tests.md` (+59 −44) is a `checks:` path. D-205 §7 names it, and its reasons hold: the step loses the verdict file's form rules and gains the answer's; the rubric copied from `sf-ac-reviewer` is untouched (`go test ./steps` passes, which holds the copy word for word); the severity definitions and the fail-exactly-when-Important rule are kept. D-017 and D-112 are not edited; D-205 supersedes them in part and is accepted by the owner judge (`docs/decisions/judgments/D-205.md`).

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `skills/sf-judge-tests/SKILL.md` changes with `steps/judge-tests.md` and `go test ./steps` passes (no drift); no literal `{{` added; `{{.Runner}}` is a `Ctx` field; the judgment list keeps 8 bullets |
| R-3 | held: `verdict_test.go` sits in `claimtest` (tools) and `sessiontest` (step); helpers carry the `verdict` prefix; each test and subtest calls `t.Parallel()` first |
| R-4 | held: `internal/tools/verdict.go` writes on `env.Stdout`, runs git through `git.go`'s `git`, and reads no `os.Getenv`; the runner change passes `brief.ToolStep` in `tools.Env` |
| R-6 | held: the step asks for the criteria, earlier findings and rules as tables in `body`, and the tool refuses a body line starting `- ` or `* ` |
| R-7 | held: `brief.ToolStep` is a lookup for the tool, not a part of the brief; no `reads` key or brief text changes for other steps |

## Findings

- no findings
