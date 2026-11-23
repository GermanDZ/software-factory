---
judge: tests
verdict: pass
sha: 6caa49db00118f6b690249dc383baa4f2d42ecb8
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `steps/steps_test.go:51` `TestSkillsInSync/T-078 AC-1` (real step and skill on disk, `checkGenerated` also checks a byte off and a missing skill) | `ok github.com/GermanDZ/software-factory/steps 0.996s`; On base: red (fails) |
| AC-2 | `cmd/factory/mergetest/studydesign_test.go:74` (real binary, fake `claude` keeps the prompt; base with a persona and J-7, with none, with a faulty J-7; `docs/vision.md` under `## Read first`) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 59.804s`; On base: red (does not build: no `runner.NoDesign`, no command; with the test's `runner` import removed the command is unknown and no prompt file exists, so the assertions fail too) |
| AC-3 | `internal/runner/studydesign_test.go:167` (new, local, edit succeed with their paths and one `advanced` line; nothing, fault naming `J-1.md` and `persona "nobody" has no file`, template, nested, base's bytes are stuck with one `stuck` line; session ran in the main checkout); `cmd/factory/mergetest/studydesign_test.go:115` (binary prints the files, exit 0, run log `advanced`, `item -`) | `ok github.com/GermanDZ/software-factory/internal/runner 158.930s`; mergetest as above; On base: red (does not build: no `StudyDesign`) |
| AC-5 | `internal/runner/studydesign_test.go:182` (branch pushed earlier from another clone; rewriting its bytes and writing nothing are stuck though the branch differs from the base; adding J-2 returns J-2 alone) | `ok github.com/GermanDZ/software-factory/internal/runner 158.930s`; On base: red (does not build) |
| AC-4 | `cmd/factory/mergetest/studydesign_test.go:135` (exit non-zero, stderr `no product directory is declared`, no prompt file, no run log); `internal/runner/studydesign_test.go:192` (`ErrNoProduct`, no session, no log) | both packages `ok` as above; On base: red (does not build) |
| smoke | `make smoke` | `smoke: pass` (no `gate.md` at the head yet) |

Each assertion reads output the code produced (the prompt the binary wrote, the paths `StudyDesign` returned, the run log, the error text from `product.Load`), not a value the test handed it. Also run: `go test -count=1 ./cmd/factory ./tools/process ./internal/product`, all `ok`; `make lint` clean.

## Earlier findings

No earlier tests verdict on this branch; the build's own review left these under `## Not checked` in `ship-notes.md` (49c2ac8), and no commit since touches the files they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: a git error from `product.Load` at the base is listed as faults for the session to fix (49c2ac8) | left |
| Nit: a rewrite to an older blob neither the base nor the branch holds counts as a change (49c2ac8) | left |
| Nit: the binary test's fake dates its branch with the shell's `date +%F`, the runner with Go's clock (49c2ac8) | left |
| Nit: a stuck design still leaves its pushed branch and pull request (49c2ac8) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/study-design.md` and `skills/sf-study-design/SKILL.md` change together, `go test ./steps` passes (the skill equals `-update`'s output), 7 judgment bullets, the AC-1 test reads the generated skill |
| R-3 | held: `cmd/factory/mergetest/studydesign_test.go` sits in `mergetest` (where `retro` is), helpers are closures named `design*`, `t.Parallel()` first |
| R-4 | held: no `os.Stdout`, `os.Getenv` or bare `exec.Command` in `internal/runner/studydesign.go` or the CLI's new case; output goes to `p.stdout`, the forge through `tools.OpenPRIfNone(r.Root, r.Environ, …)` |

## Checks changed

`.claude/factory.yml` (+4: `read_first: study-design: [docs/vision.md]`) is named by D-143 §6, which the branch adds and the owner judge accepted; its reason (the definition the session reads, `product:` left to T-082 per D-141 §7) holds.

## Findings

- Nit: CLAUDE.md:26: the command list names `bin/factory retro` and `bin/factory journeys` but not `bin/factory study-design`; add it with its decision (D-143), noting it refuses here until T-082 declares `product:`.
