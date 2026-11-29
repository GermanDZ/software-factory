# T-085 ship notes

## What was built

- **Stage 1, AC-1**: `make test-times` (`tools/testtimes`, D-152). It prints each package's elapsed seconds from `go test -json`, slowest first, then the wall clock from the pipeline's start. It exits non-zero naming each failed package or package that does not build, and also when go test itself exited non-zero. Failed tests' output and compiler errors go to stderr.
- **Stage 2**: `tools/judgeeval`, `internal/dashboard`, `tools/bench` and `internal/runner`'s pace tests used to run serially. Their tests now pass their children an environment instead of setting the process's, and they run in parallel (D-153). `internal/runner`'s long tests run their fixture-building subtests in parallel. `runnerSerial` keeps only `TestAdopt`.
- **Stages 3 and 4 were not built in this session** (copying fixtures, and fewer engine and tool git starts per command). AC-2 is a `[tried]` criterion, so no test names it, and `built` does not wait on them. The numbers below show the suite is still CPU-bound above the 60 s target. Stages 3 and 4 are the plan's next steps, as one or more follow-up items or a second build of this branch.

## Measurements on the build machine (8-core Mac, not quiet)

Each package run alone, at the tip (`/usr/bin/time -p go test -count=1 ./<pkg>`), load average 6 to 14:

| package | plan's Facts (alone, load 36 to 57) | tip |
|---|---|---|
| tools/judgeeval | 90 s | 18.5 s (with `-race`) |
| internal/dashboard | 38 s | 9 s (with `-race`) |
| tools/bench | serial, 3 tests | 14 s (with `-race`) |
| internal/runner | 88 s | 44 s (CPU 94 s user, 145 s sys) |

The whole suite, `make test-times` at the tip (db5e102's parent, 94896fe), uptime load 6.2 before and 97 at the end: exit 0, **wall 191 s**, `/usr/bin/time` 479 s user and 740 s sys. The plan's Facts at `origin/main` read wall 287 s and 1365 CPU s under heavier load. Slowest packages under the full run: internal/runner 158 s, cmd/factory/prtest 145 s, gatetest 122 s, mergetest 122 s, sessiontest 121 s, statustest 102 s, claimtest 93 s, internal/state 86 s. Under `go test ./...` a package's time includes waiting on the others beside it. The 1218 CPU s floor is 152 s of wall on 8 cores, so the under-60s target needs stages 3 and 4's CPU cuts.

No test lost, checked against the merge-base (e6ba345): `go test -list '.*' ./...` named 369 top-level tests there and 370 at the tip, none missing (`comm -23` empty); every `<ID> AC-n` a `*_test.go` names there is still named.

## For the owner's try (AC-2)

- At `origin/main` (no `make test-times` there), from a worktree at it: `go test -count=1 -json ./... | go run -C <this branch's worktree> ./tools/testtimes`.
- At the branch's tip: `time make test` and `make test-times`.

## Ship review

- The base merged clean (origin/main already in the branch). The item read `verified`: the tests judge's pass at e093eb9 holds for this head, and no commit outside `docs/work-items` came after it, so `/code-review` and the acceptance reviewer did not run. The verdict has no findings; its earlier-round marks are the three lines under Not checked, left.
- Test plan: `make check` at this head, green (lint, every test, build; 3m36s, load not quiet).
- Owed checks: AC-2 `[tried]` ships open (D-085): a person runs it on a quiet 8-core Mac. This tip is not expected to meet under 60 s (stages 3 and 4 not built).
- Gotchas: a timing target is a person's try, not a test; under `go test ./...` a package's elapsed time includes waiting on the others.

## Not checked

- Nit: the `--- PASS` count comparison of `go test -count=1 -v ./...` at the merge-base and the tip (the plan's Verification) was not run. It is two more full runs. Only `t.Parallel()` lines and environment plumbing changed in test bodies, and the `-list` comparison above found no top-level test lost.
- Nit (code review): `tools/judgeeval`'s `gitOut` still runs git with the process's environment, not the `env` `judgeEval` was given. It has 31 callers, and this repository's rule is that git children keep the process's environment (`internal/environ`'s package doc). `testgit` puts `GIT_CONFIG_GLOBAL` in the process, so the `HOME` the tests used to move never chose git's config. `tools/bench`'s git calls were moved to the env.
- Important: stages 3 and 4 of the plan were not built (see above). AC-2's try at this tip is not expected to meet under 60 s.
