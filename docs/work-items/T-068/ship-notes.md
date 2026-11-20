# T-068 ship notes

## Summary

Every test package takes its git environment from `internal/testgit` (maintenance and gc off, operator's global config out). The tests judge passed at 37ef9f8 with no findings; no commits outside `docs/work-items` since, so `/code-review` was not run. Gate passed at c597204, smoke passed.

Test plan: `factory gate T-068` (`make check`, `make smoke`); `factory evidence T-068`.

Gotchas: AC-4 is `[tried]`: it ships open, for a person to measure on an 8-core Mac.

## Not checked


- Nit: AC-3's scan counts a package as running git when a test file holds the string literal `"git"` or imports `internal/gitfixture` or `cmd/factory/internal/factorytest`; a package whose tests reach git only through engine code, a shell script string or a binary it builds itself would pass unwired. Every package that runs git today is caught (the test lists twelve it must find); a trace-based probe per package would cost a second `go test ./...`.
- Nit: AC-3's file check fails on any mention of `GIT_CONFIG_NOSYSTEM`, or of `GIT_CONFIG_GLOBAL` outside its two exceptions, comments included, and the exceptions cover whole files. Stricter than the criterion's "sets", on purpose: a name match cannot tell an assignment from its pieces, and a comment that needs the name can say "the global git config".
- Nit: `tools/process`'s git on the real checkout no longer reads the operator's `safe.directory`, which git reads only from system, global or command-line config; a checkout owned by another uid (a bind mount in a container) fails there, as `go build`'s VCS stamping already does.
- Nit: the test git config holds no identity, as the old empty file did not; every package passes with `user.useConfigOnly=true` in the review's run, so no test relied on the operator's.
