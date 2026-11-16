---
judge: tests
verdict: pass
sha: 98e436ecb2d8cd321fcdb9ee004b19079400bb47
---

## Criteria

Since the last verdict (at a81fa79, pass) the branch merged `origin/main` (f6b05fb, T-034) in b5a053c and fixed the one call that merge broke in eb72b28 (`fence` → the base's exported `Fence`, `internal/brief/brief.go:217`). Everything else since then is inside `docs/work-items/T-035/`.

`factory evidence T-035` ran the head's lines green (`ok cmd/factory 256.771s`, `ok internal/runner 82.943s`, `ok tools/process 4.799s`), then hit the 600 s limit of one foreground call before its On base column finished. So the base check was run by hand, at the subtest level: a scratch worktree at the merge base f6b05fb with the branch's `*_test.go` laid over it, `go test -count=1 -v -run 'MergeSelf|ThisRepository'`. `internal/runner` does not build there (`res[1].Held` is new); with that one condition removed from the scratch copy, every runner subtest fails its assertion on the base.

These subtests pass on the base, each naming behaviour the base already had:

- AC-3 (`cmd/factory/mergeself_test.go:137`): the plan's Facts say AC-3 already holds for a ship that ran `factory done`; the test guards it against the new `shipped → sf-ship` edge (it asserts next is neither `merge` nor `sf-ship` after a real `--no-ff` merge pushed to the base).
- AC-8's brief case (`:265`): AC-8 says nothing changes under `merge: owner`. Its runner case (`internal/runner/mergeself_test.go:74`, `--disallowedTools Bash(gh pr merge:*)`) fails on the base.
- AC-4's `forge: none` case (`:129`) and AC-5's `merge: owner` case (`:238`) guard unchanged modes; each criterion's other test fails on the base.

Every test runs the built binary on a fixture repository, with a fake `gh` that refuses unknown calls, or runs `Runner.Run` and `r.claude` with a fake `claude` that pushes a real merge or records its argv; AC-9 reads the checkout's adapter and vision. The branch adds one decision, `docs/decisions/D-071.md` (`proposed`), and edits no accepted one. The item's `status: in-progress` claims nothing.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergeself_test.go:205`, `:226` | `ok cmd/factory 23.397s`; on base both FAIL |
| AC-2 | `cmd/factory/mergeself_test.go:248`; `internal/runner/mergeself_test.go:60`, `:84` | `ok internal/runner 4.601s`; on base all FAIL |
| AC-3 | `cmd/factory/mergeself_test.go:137` | `ok cmd/factory 23.397s`; on base PASS (base behaviour, see above) |
| AC-4 | `cmd/factory/mergeself_test.go:108`, `:129` | `ok cmd/factory 23.397s`; on base `:108` FAIL, `:129` PASS (forge none unchanged) |
| AC-5 | `cmd/factory/mergeself_test.go:169`, `:191`, `:238` | `ok cmd/factory 23.397s`; on base `:169`, `:191` FAIL, `:238` PASS (merge owner unchanged) |
| AC-6 | `cmd/factory/mergeself_test.go:305`, `:325`, `:340`; `internal/runner/mergeself_test.go:198` | `ok cmd/factory`, `ok internal/runner`; on base all FAIL |
| AC-7 | `internal/runner/mergeself_test.go:147` | `ok internal/runner 4.601s`; on base does not build, and FAIL by assertion without `Held` |
| AC-8 | `cmd/factory/mergeself_test.go:265`; `internal/runner/mergeself_test.go:74` | `ok cmd/factory`, `ok internal/runner`; on base `:265` PASS (nothing changes), `:74` FAIL |
| AC-9 | `tools/process/mergeself_test.go:15` | `ok tools/process 2.134s`; on base FAIL |
| smoke | `make smoke` | `smoke: pass` (gate.md `## Smoke` at eb72b28: pass) |

## Findings

- no findings
