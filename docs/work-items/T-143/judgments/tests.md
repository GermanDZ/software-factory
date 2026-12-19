---
judge: tests
verdict: pass
sha: 4373e550dd9ce490a598fbc265950b858decf7a6
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/churn_acceptance_test.go:78` (`TestAcceptanceT143Churn`) | `ok github.com/GermanDZ/software-factory/tools/process 0.509s`; On base red (`does not build`: `gitfixture.Init`/`Clone` are undefined there, and the base has no `test-churn` target, so the Makefile assertion would fail too). The mutant runs that were logged before the evidence's ten-minute limit show this test killing mutants of `tools/churn`: it found a missing bound, a wrong total and a missing 'bound' in the message. It reads the real Makefile and runs the real tool. Its bound, 173000, is the figure D-236 records. |
| AC-2 | `internal/gitfixture/source_acceptance_test.go:314` (`TestAcceptanceT143Source`) | `ok github.com/GermanDZ/software-factory/internal/gitfixture 0.567s`; On base red (`does not build`: no `Shared`, `Init`, `Clone`); the scan would still fail on the base's factorytest `git init`s, which pass no `--template=` |
| AC-3 | `internal/gitfixture/shared_acceptance_test.go:207` (`TestAcceptanceT143Shared`) | `ok github.com/GermanDZ/software-factory/internal/gitfixture 0.567s`; On base red (`does not build`: no `Shared`) |
| AC-4 | none, `[tried]` | waiting for a try. The mark holds: comparing wall clocks on one machine is a person's try |
| AC-5 | none, `[tried]` | waiting for a try. The mark holds: only a person can watch `fseventsd`'s CPU |
| smoke | `make smoke` | `smoke: pass` (also `pass` in gate.md's `## Smoke` at cf33aad) |

`factory evidence T-143` hit the ten-minute limit inside its Mutants column, so the table never printed. The On base results above come from its logged base runs, which show `does not build` for `tools/process` and `internal/gitfixture`. The one commit since round 1 outside `docs/work-items` is cf33aad, which changes only `internal/sandbox/sandbox_test.go`. `go test -count=1 ./internal/sandbox` is ok with `TMPDIR=/Volumes/FactoryScratch/tmp` and ok with `env -u TMPDIR`. `go test -count=1 ./internal/testgit` is ok.

Checks changed: the `Makefile` change is the decision D-237 names. `churn_acceptance_test.go` is AC-1's own test. The other `tools/process` edits move `git init`/`clone` onto `gitfixture`, as D-239 requires. Decisions D-235 to D-239 are new files, and no decision file was edited.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked, Important: the title's 'a tenth' is not reached; the bound is 173000 (D-236) (1a4eec3) | left: no commit since changed `tools/churn`. AC-1 allows a figure a decision records |
| Not checked, Pre-existing: `internal/sandbox`'s `TestProfile` fails with `TMPDIR` outside `/private` (1a4eec3) | fixed in cf33aad: it compares with `filepath.EvalSymlinks` and passes on the scratch volume |
| Not checked, Nit: only `cliRepo(t, nil)` read-only statustest tests share a repository (1a4eec3) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: no new test file under `cmd/factory`; edited files stay in their packages; the new helper `cliShared` takes `cli_test.go`'s prefix |
| R-4 | held: no non-test file under `cmd/factory/internal/cli`, `internal/runner` or `internal/tools` changes |
| R-7 | held: only `internal/brief`'s tests change; `brief.Build` is untouched |

## Findings

- Nit: docs/gotchas.md:129: still says `internal/sandbox`'s `TestProfile` fails on a `TMPDIR` outside `/private` and must be run with `env -u TMPDIR`, but cf33aad fixed that and the test passes on the scratch volume; drop the last sentence
