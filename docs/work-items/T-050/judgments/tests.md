---
judge: tests
verdict: fail
sha: 13479db51cbf7a7a23e093745e9ca93024b4cca0
step_hash: 3a0a46bb10a8
release: v0.1.1-0.20261121080111-59480fa4d646
model: opus
effort: medium
---

## Criteria

`factory evidence T-050` at 13479db: every criterion passes on the branch and is red on the base (59480fa). AC-1 and AC-6 read `does not build` there. For AC-1 the assertion would fail anyway: on the base an observed `fail` has no observe path, so it reads `refuted`. AC-6 describes what the base already does (no `observe:` routes as today). Its test cannot build on the base only because the package's other tests use `ObservedCoversHead`/`SpecCurrent`, so `does not build` is expected there.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/observe_test.go:20`, `:51` (`TestObservedTestsJudge`: no verdict → built/sf-judge-tests; current pass and fail → verified/sf-ship, finding in no note; stale and `owner` still owe the judge; 3 fail rounds stay verified; the observed cover line reads shipped, and it does not cover an enforced fail) | `ok  github.com/GermanDZ/software-factory/internal/state 29.626s`; both subtests `--- PASS` |
| AC-2 | `internal/state/observe_test.go:84`, `:112` (`TestObservedSpecJudge`); `internal/brief/observe_test.go:28` (`TestObservedSpecFindingsInNoBrief`: the enforced revise brief carries the finding; observed, `brief.Build` for next, `revise-item`, `plan`, `build` does not) | `ok  .../internal/state`; `ok  .../internal/brief 7.133s`; all three `--- PASS` |
| AC-3 | `cmd/factory/prtest/observe_test.go:27`, `:92` (`TestObservedJudgeInPullRequest`: the real `pr` body has `## Observed judge: tests` and `: spec` with verdict and findings, nothing under Not checked, no `--draft`, the observed cover line, read back past verified; without observe it drafts and has no section); `internal/brief/observe_test.go:66` (build, ship and default briefs lack both rounds' findings; judge-tests keeps them); `internal/state/observe_test.go:156` (`TestSpecCurrent`) | `ok  .../cmd/factory/prtest 3.424s`; all four `--- PASS` |
| AC-4 | `cmd/factory/mergetest/observed_test.go:58`, `:109`, `:139` (`TestOutcomesObserved`: the binary's `log --outcomes` and `--json` give `observed tests: failed 2 (1 reworked), passed 1 (1 reworked)`, stale and enforced-at-merge items not counted; squash counted, stale fast-forward not; spec fail before done counted; no observe gives no line and `[]`) | `ok  .../cmd/factory/mergetest 3.479s`; all three `--- PASS` |
| AC-5 | `cmd/factory/statustest/observe_test.go:12` (`TestObserveRefused`: `status` with `--config` naming owner, questions, nope, and an unrun spec exits non-zero naming it; the base's own adapter likewise; `observe: [tests]` exits 0); `internal/adapter/adapter_test.go:209` (`TestObserve`) | `ok  .../cmd/factory/statustest 1.281s`; `ok  .../internal/adapter 0.107s`; both `--- PASS` |
| AC-6 | `internal/state/observe_test.go:127` (`TestNoObserveUnchanged`: no `observe:` and `observe: []` give refuted/sf-build, unready/sf-revise-item and needs-owner with findings in notes; observing tests leaves spec enforced) | `--- PASS: TestNoObserveUnchanged` |
| smoke | `make smoke` | In this session's environment, `fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`, exit 128. The cause is the runner's push lock (`GIT_CONFIG_COUNT=2`, `remote.origin.pushurl`), which reaches the smoke's own temporary clone, not this branch. With those variables cleared for the smoke alone: `smoke: pass`. See the Pre-existing finding. |

`go test -count=1` over `./internal/adapter ./internal/state ./internal/brief ./internal/tools ./internal/outcome ./steps ./tools/process`: all `ok`. `./steps` passing means the ship skill did not drift: the template's false branch renders the old text byte for byte.

## Earlier findings

There is no earlier tests verdict on this branch. The two lines come from the build's own `ship-notes.md` Not checked (fddaf70). No commit since has changed the files they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `internal/outcome/observed.go`: `ObservedRows` reads the observed judges from the adapter at each merge, but `items_dir` and `bookkeeping` from today's adapter (fddaf70) | left |
| Nit: AC-3's brief half is tested through `brief.Build` on a `verified` item with `--step build`, not on a `commented` item with a review thread (fddaf70) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are unchanged. `ownWorkUnchanged` only takes the base as a parameter, for `OwnWorkUnchangedAgainst` in the outcomes. |
| R-2 | held: `steps/ship.md` changed, `skills/` did not, and `go test ./steps` passes. `.ObservedTests` is on `steps.Ctx`. |
| R-3 | held: the new tests are in `statustest`, `prtest` and `mergetest`, with prefixed helpers (`observedSec`, `obsRepo`, `obsRun`), and each calls `t.Parallel()` first. |
| R-4 | held: the diff adds no `os.Stdout`, `os.Getenv` or bare `exec.Command` under `cli`, `runner` or `tools`. The outcomes lines are written to the `out` writer. |
| R-5 | does not hold: see the first finding. The logical view row and the default (nil) are there, and `examples/studiolo.factory.yml` has the line. `examples/kaze.factory.yml` and `steps/inception.md` do not. |
| R-7 | held: no new part. `earlier` reads git as before. With `observe:` absent its flag is true and the text is the same bytes. |

## Findings

- Important: steps/inception.md:72 and examples/kaze.factory.yml:16: the new adapter field `observe` has no commented line in the inception step's adapter template or in the kaze example, which review rule R-5 requires of every field added to `adapter.Adapter` (judge_rounds and bookkeeping sit there); a repository made by inception never learns the field exists; add `# observe: [tests]   # judges whose verdicts route as a pass while they are measured; only tests and spec (D-126)` beside `judge_rounds` in both, then `go test ./steps -update` and `make skills`.
- Pre-existing: tools/smoke/smoke.sh:17: the smoke clears `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM` but not `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_n`/`GIT_CONFIG_VALUE_n` (nor `GIT_CONFIG_PARAMETERS`), so in a runner session with the push lock its temporary clone's push goes to `.git/factory/no-push/nowhere.git` and `make smoke` exits 128 although the binary is fine; unset those variables after line 17.
