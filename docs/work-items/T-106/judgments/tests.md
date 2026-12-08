---
judge: tests
verdict: pass
sha: 097533c2ff3bb44adb805706f9c5cb2d013e2b02
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261208123448-b6924d225bc8
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/cmdkey_test.go:37` `TestBriefNamesTheCommandKey` "T-106 AC-1: …" | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 3.633s`; On base: red (fails) |
| AC-2 | `cmd/factory/statustest/cmdkey_test.go:62` `TestBriefNamesTheCommandKey` "T-106 AC-2: …" | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 3.633s`; On base: red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Both tests run `factory brief` on a real clone with a bare origin and a pushed claiming branch, and match the text the brief renders from the adapter, not a value they pass in; both are red on the base, whose fallback named no key, file or line. Each also checks the declared case (the command named alone, no key), so a fallback taken for every command would fail. `internal/brief`, `steps` and `tools/process` pass on the branch.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the test is in `statustest` beside the other `brief` command tests, calls `t.Parallel()` first in the test and each subtest, and changes no process state (see the Nit on the helper `undeclared`'s name) |
| R-7 | held: `brief.Undeclared` changes only the text `{{cmd}}` renders; no new part, and the brief is still built from git |

Docs: the logical view's brief paragraph and scenario 2's guarantees and tests name `brief.Undeclared` and the two tests; D-187 is a new file, accepted by the owner judge's verdict; no decision edited. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- Nit: cmd/factory/statustest/cmdkey_test.go:11: AC-1 asks for a fixture whose `.claude/factory.yml` has a `commands:` map without `fast`, but the test commits an adapter with no `commands:` map and passes the map through `--config`; the lookup is the same `a.Commands`, so the outcome holds, but committing the map in the clone's `.claude/factory.yml` would match the criterion's words.
- Nit: cmd/factory/statustest/cmdkey_test.go:30: the helper `undeclared` does not carry the file's `cmdKey` prefix (R-3's "names its helpers with its own prefix"), so another branch's `undeclared` in `statustest` would not compile beside it; rename it `cmdKeyUndeclared`, or call `brief.Undeclared`.
