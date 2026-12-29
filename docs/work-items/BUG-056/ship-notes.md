# BUG-056: ship notes

## Not checked

- Nit: the race and its fix were not run on Linux. No Linux machine was running here, so `internal/testbin/writefile_linux_test.go` was only vetted with `GOOS=linux go vet`. AC-3 is that try.
- Nit: `internal/gitfixture/built.go`'s `copyTree` still copies with `os.CopyFS`, which keeps an executable's mode and takes no lock. A run of the `cmd/factory`, `internal` and `tools` test packages that use it, with the copied executables logged, found only git's `hooks/*.sample` in `gitfixture`'s own test, which nothing runs. What a test gets to write in comes from `borrowTree`, which uses the helper.
- Nit: `tools/judgeeval/evalcase/prepare.go:60` copies the module's files with their modes. It is the tool's own code, not a tests-only package, and only `go test` and `go build` run on the copy.
