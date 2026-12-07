---
judge: tests
verdict: pass
sha: 566bc97294bcd98b59064334074e1d4f4fc463a1
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207110800-9909983e9202
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/testgit/testgit_test.go:174` `TestNoHostIdentity` | `ok  github.com/GermanDZ/software-factory/internal/testgit 0.512s`; On base: red (fails), a real assertion: "git commit with no identity succeeded as \"… <…@GDZ-MacBookAir.local>\"; want it refused" |
| AC-2 | `cmd/factory/sessiontest/identity_test.go:17` `TestFixturesCommitWithTheirOwnIdentity` | `ok  github.com/GermanDZ/software-factory/cmd/factory/sessiontest 15.408s`; On base: red (fails) on its precondition (`user.useConfigOnly` unset). The criterion's whole claim ("`make check` passes under that environment") was checked by running `make check` at this head on the Mac, where git now refuses a host-derived identity: exit 0, no `FAIL` line; `TestModelOverrides`, `TestPluginDir` (sessiontest), `TestWalkCommand`, `TestStudyCommand` (mergetest) among the passing packages |
| AC-3 | none: `[tried]`, waiting for a try | the release workflow on a pushed tag; no test can reach it before a tag is pushed, so the mark holds |
| smoke | `make smoke` | `smoke: pass` |

The AC-1 test reaches real git under `testgit.Env()` with every identity variable dropped, asserts git's own "identity unknown" output, and checks the same repository commits once it names an identity; it would fail with the `[user]` section deleted, as the base run shows. The AC-2 test commits with plain git in the two fixture clones the factory binary commits in (`factorytest.PlugRepo`, `modelsRepo`), no `-c` and no `GIT_AUTHOR_*`, and reads the author back from `git log`; the identity it compares (`t <t@example.com>`) is the fixture's, but the point is that the clone's own config carries it, which a `-c` on one command (the base's `PlugGit`) does not.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `identity_test.go` sits in `sessiontest` beside `models_test.go` and `plugin_test.go`, adds no helpers, and calls `t.Parallel()` first in the test and its subtest |

## Diff checks

Decisions: D-172 is new and supersedes D-104 §2 in part; D-104's file is not edited, and D-172's owner verdict is on the branch. Docs: `docs/gotchas.md`'s testgit entry, the development view's `internal/testgit` row and the physical view's CI row name `user.useConfigOnly`. The item's `status: in-progress` claims no more than the tests show.

## Findings

- no findings
