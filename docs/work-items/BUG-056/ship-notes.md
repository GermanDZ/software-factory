# BUG-056: ship notes

## Summary

Every executable a test writes now goes through one helper in `internal/testbin`, which holds `syscall.ForkLock` for reading from before the open until after the close (D-267). A test in `tools/process` fails on a test that writes one itself.

AC-1 and AC-2 are met. AC-3 is `[tried]` and ships open: it is a person's run on Linux after the merge. The branch changes paths under `checks:` (`tools/process/`, `tools/smoke/`, `tools/stage/`), so the owner merges the pull request (D-254).

The tests judge passed 64b4114, and no commit since changes anything of the branch's own outside `docs/work-items`, so neither `/code-review` nor the acceptance reviewer ran at ship. The verdict's one Nit (the AC-2 test reads only `os.WriteFile` and `os.Chmod`) is left: AC-2 asks for those two forms, the judge found no test code writing an executable another way, and a change would send the branch back to the judge.

Test plan: after the clean merge of `origin/main`, `go test -count=1 ./tools/process/ ./internal/testbin/` passed and `GOOS=linux go vet ./internal/testbin/ ./internal/runner/` was clean. The gate is the runner's, after this session.

Gotchas: a test that needs an executable file writes it with the `internal/testbin` helper, never `os.WriteFile` or `os.Chmod` (`docs/gotchas.md`).

## Not checked

- Nit: the race and its fix were not run on Linux. No Linux machine was running here, so `internal/testbin/writefile_linux_test.go` was only vetted with `GOOS=linux go vet`. AC-3 is that try.
- Nit: `internal/gitfixture/built.go`'s `copyTree` still copies with `os.CopyFS`, which keeps an executable's mode and takes no lock. A run of the `cmd/factory`, `internal` and `tools` test packages that use it, with the copied executables logged, found only git's `hooks/*.sample` in `gitfixture`'s own test, which nothing runs. What a test gets to write in comes from `borrowTree`, which uses the helper.
- Nit: `tools/judgeeval/evalcase/prepare.go:60` copies the module's files with their modes. It is the tool's own code, not a tests-only package, and only `go test` and `go build` run on the copy.
