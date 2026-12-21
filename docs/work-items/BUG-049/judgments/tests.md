---
judge: tests
verdict: pass
sha: 5375bdf288a73e4b19d15e366204158035671eed
step_hash: 0b668eb10661
release: v0.4.2-0.20261221083740-4dae5232595b
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/gatetest/tmpdir_test.go:54` TestGateTmpdir "BUG-049 AC-1: …" (gate pass, gate fail, smoke, gate --base, run through the real factory with TMPDIR set to an empty directory) | `ok github.com/GermanDZ/software-factory/cmd/factory/gatetest 2.106s`; On base red (does not build), but the assertions would fail there too: on the base `lockedEnv` sets no TMPDIR, so the command's `$TMPDIR` is the operator's (the `got == tmp` check) and its three directories stay in it. Mutants 1/8: the tried mutants are mostly in `internal/runner`, which a gate never reaches; every lockedEnv caller (gate, evidence, onbase, mutants) goes through the one changed function. |
| AC-2 | `cmd/factory/gatetest/tmpdir_test.go:82` TestGateTmpdir "BUG-049 AC-2: …" (SIGKILL, SIGTERM, exit 2 as a timeout's panic) | `ok github.com/GermanDZ/software-factory/cmd/factory/gatetest 2.106s`; On base red (does not build); the same assertions fail on the base for the reason above. |
| AC-3 | `cmd/factory/sessiontest/runtmp_test.go:110` TestRunLeavesNoTemporaries "BUG-049 AC-3: …" (built binary, unsandboxed fake session, read-only dir left) | `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 3.288s`; On base red (does not build); on the base the session's TMPDIR is the operator's, which the prefix check and the leftover check both catch. |
| AC-4 | `cmd/factory/sessiontest/runtmp_test.go:128` "BUG-049 AC-4: …" (session and the ship's gate both write under `go env GOCACHE`) | `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 3.288s`; On base red (does not build); on the base `go env GOCACHE` is the operator's `cache`, which `c == cache` and the leftover check catch. |
| AC-5 | `cmd/factory/sessiontest/runtmp_test.go:172` "BUG-049 AC-5: …" (three steps, 2 MiB each, cap 1 MiB, size read by the session itself with du) | `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 3.288s`; On base red (does not build); Mutants 4/8, and the evidence shows a mutant run failing with `step 2 started with the run's cache at 2048 KiB, over the 1 MiB cap`, so the assertion reaches `trim`. |
| AC-6 | `cmd/factory/sessiontest/runtmp_test.go:201` "BUG-049 AC-6: …" (a reaped pid's dir, a live `sleep`'s dir, a non-pid name) | `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 3.288s`; On base red (does not build); a mutant run failed it with `the dead run's cache … is still there`, so it reaches `sweepCaches`. |
| AC-7 | none (`[tried]`) | waiting for a try; a day's run on the operator's disk is not reachable from a test, so the mark holds. |
| smoke | `make smoke` | `smoke: pass` |
| other | `go test -count=1 ./internal/runner ./internal/tools ./internal/environ ./tools/process` | `ok …/internal/runner 114.312s`, `ok …/internal/tools 1.321s`, `ok …/internal/environ 0.009s`, `ok …/tools/process 87.327s` |

The changed tests of done items (BUG-050 AC-1 in `cmd/factory/sessiontest/tmpdir_test.go`, T-126 AC-3 in `internal/runner/sandbox_test.go`) are read anew under D-241, which supersedes the clauses they held; decisions are appended (D-241 and its judgment), none edited. The process, physical and development views and gotchas name the new TMPDIR, GOCACHE and `FACTORY_GOCACHE_CAP`. The item's status is `in-progress`, which claims nothing beyond the tests.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held in part: both new files sit in their command group's package and call `t.Parallel()` first; `runtmp_test.go`'s helpers `entries`, `fileLines` and `operatorDir` carry no file prefix (see the Nit) |
| R-4 | held: no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh", …)` added; the temp directories come from `environ.MkdirTemp` on the given env (the `os.TempDir()` fallback is a Nit) |

## Findings

- Nit: cmd/factory/sessiontest/runtmp_test.go:79: helpers `operatorDir`, `entries` (:88) and `fileLines` (:101) are generic names with no prefix of their file, against R-3, so a parallel branch adding an `entries` helper to sessiontest breaks the package's build; rename them `runtmpOperatorDir`, `runtmpEntries`, `runtmpLines`.
- Nit: internal/runner/tmp.go:62: when the runner's environment names no TMPDIR, `startCache` falls back to `os.TempDir()`, a process-wide read of TMPDIR (as does `environ.MkdirTemp` with an env naming none), which in-process code under R-4 avoids; harmless for the binary, where both are the same environment.
