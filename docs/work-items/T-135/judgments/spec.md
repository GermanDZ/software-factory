---
judge: spec
verdict: fail
sha: e0b99e740e89b16097c104b6ef5195c46b1c657f
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is `make lint`'s exit and output on a copied tree with an added function (the copy-and-run pattern `tools/process/lint_test.go` already uses for T-113); AC-2 reads `go.mod` and the Makefile, as T-113's pin test does, which a chore about the gate's own tooling may state |
| 2 one session's worth | yes | a Makefile line, a `go.mod` tool pin, two tests in `tools/process`, a decision |
| 3 scope in and out | yes | Scope and "Not in scope" |
| 4 no open call | no | Scope's "kept with the reason beside it"; Notes' second draft decision |
| 5 within the vision | yes | the repository's own gate; vision.md "Running this repository's own development through the factory" |

## Findings

- 4 no open call, Scope ("kept with the reason beside it") and Notes' second draft decision ("T-113 decides … how a finding is silenced with its reason. This item follows that pattern"): T-113's mechanism (D-210 §1) is staticcheck's `//lint:ignore <check> <reason>` on the line, which `golang.org/x/tools/cmd/deadcode` does not read; deadcode has no in-source ignore, only `-filter` on package paths. So how a kept function stops failing the target is undecided, and the build session would have to make that call. Smallest rewrite: replace "or kept with the reason beside it" with one of: (a) "is removed; nothing is kept" (fits today's empty output at `57623848`), or (b) a draft decision in Notes naming how it is kept, e.g. a file of `<package>.<function>  <reason>` lines that the `lint` target subtracts from deadcode's output, or a `//deadcode:keep <reason>` comment the target greps for. Then correct the second Note so it says T-113 settles only the `go.mod` pin, not the silencing.
