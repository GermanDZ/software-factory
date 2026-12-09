---
judge: tests
verdict: pass
sha: 6a5edb6795ca0d2b5fa38aed33ae5b75be7986f8
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/dist_test.go:213` `TestDist` "T-114 AC-1: make dist leaves SHA256SUMS with one line per binary, and shasum -a 256 -c passes in dist" | `--- PASS` (0.87s); `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 2.866s`; On base: red (fails, "make dist left no SHA256SUMS") |
| smoke | `make smoke` | `smoke: pass` |

AC-1's test runs the real `make dist VERSION=v0.0.0-test` with `DIST` in a temp directory, computes each binary's sha256 itself from the file (`distSums`), compares every line of `SHA256SUMS` against those digests and the bare names, requires one newline-ended line per platform and no other, and runs `shasum -a 256 -c SHA256SUMS` in the directory. Nothing it asserts is a value it supplied; with the Makefile's new lines removed it fails, as the On base column shows. The second new subtest (a stray file and an old `SHA256SUMS` already in `DIST`) also fails on base and passes here, so the file is rewritten whole and lists only this build's binaries (D-200 §2). The T-005 AC-3 subtest's entry count moved to platforms + 1, consistent with the new file.

Checks changed: `Makefile` (+8 −4) is named by D-200 (Origin and §1), accepted by the owner judge; its reasons hold: the sum is taken after the loop, a failed build hits `|| exit 1` first, and only `$$names` from `PLATFORMS` are summed. Docs affected (README, development and physical views, scenario 15) are updated on the branch; the workflow needs no change since it uploads `dist/*`. No decision log is edited; D-200 and its judgment are new files. The item's status `in-progress` claims nothing beyond the tests.

| Rule | Holds |
|------|-------|
| R-3 | held: the new subtests sit in `claimtest`'s existing `dist_test.go`, helpers are prefixed `dist` (`distMakeIn`, `distSums`), and both new subtests call `t.Parallel()` under a parallel `TestDist` |

## Findings

- no findings
