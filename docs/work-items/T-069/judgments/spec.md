---
judge: spec
verdict: pass
sha: 5a95237d201e963d46365a88f8a9cf1c665ac6a3
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is `make -s -n` output compared with `go list ./...` minus six packages that exist (`cmd/factory/{claim,gate,merge,pr,session,status}test`); AC-2 is the text of `docs/process.md` and `CLAUDE.md`; AC-3 is a wall-clock try on a named machine, marked `[tried]` with how to try it, as T-064 AC-5 was |
| 2 one session's worth | yes | one Makefile target, two doc edits, two tests in `tools/process` |
| 3 scope in and out | yes | Scope; "Not changed": `make test`, `make check`, `factory gate`, `commands.fast` |
| 4 no open call | yes | Notes draft the three calls: package list computed from `go list`, `cmd/factory` itself kept, `commands.fast` unchanged |
| 5 within the vision | yes | the step library and this repository's own development, `docs/vision.md` In scope |

## Notes for the build

AC-1 reads the packages from `make -n`'s output, so the list has to be expanded by make (a `$(shell go list ./... | grep -v ...)` variable), not by the recipe's shell (`$$(go list ...)` in the recipe prints unexpanded). The Notes' grep is an example, compatible with either; pick the one AC-1 can read.
