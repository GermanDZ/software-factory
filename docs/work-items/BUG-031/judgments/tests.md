---
judge: tests
verdict: pass
sha: 60a3c9cf2280691ff1ef75aebb4358eebfd6812e
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/nextid_test.go:207`, `:210` (`TestNextIDWidth` "BUG-031 AC-1: …") | `ok  github.com/GermanDZ/software-factory/cmd/factory/claimtest 2.914s`; both subtests PASS; On base: red (fails), `printed "T-007\n"` and `"D-002\n"` |
| AC-2 | `cmd/factory/claimtest/nextid_test.go:211`, `:212`, `:213` | same run, three subtests PASS; On base: red (fails), `T-013` and `T-010` on the base |
| AC-3 | `cmd/factory/claimtest/nextid_test.go:214`, `:217`, `:218`, `:219`, `:220` | same run, five subtests PASS; On base: red, from `:220`'s `D-2` only |
| smoke | `make smoke` | `smoke: pass` |

Each test builds a real bare origin and clone, commits the ids on `origin/main` and runs the built binary (`toolsRun(bin, …)`, `--offline next-id`), and then compares its stdout, whole, with a literal. On the base, AC-1 and AC-2 fail on the assertion itself (the output shows `T-007`, `D-002`, `T-013` and `T-010`), so they would fail if the change were removed. AC-3's padded cases (`T-007`, `T-0013`, `BUG-001`) and its mixed-width case `T-008` pass on the base because the criterion describes behaviour the base already had: "Padded ids keep their width" and "still prints `BUG-001`". That makes them regression guards for the floor's removal, not a finding. AC-3's red On base comes only from `:220`, where a one-file decisions log's `D-1` gives `D-2`.

I also ran `go test -count=1 ./internal/tools ./internal/dashboard ./steps ./tools/process`, and all four passed. That covers the dashboard's overrule, now `D-3` beside `D-1`/`D-2`, the skills being in sync and the scenarios quoting tests that exist.

The diff's docs are current. D-176 amends D-018 §3 and leaves D-018 itself unedited. A grep finds no other place, outside decisions and history, that still states the three-digit floor. Scenario 12, the gotcha on the dashboard, `steps/item.md` and its skill, and T-033's scenario name all follow the change. The item's `status: in-progress` claims nothing beyond what the tests show.

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/item.md` and `skills/sf-item/SKILL.md` change together, and `TestSkillsInSync` (`./steps`) passes |
| R-3 | held: `TestNextIDWidth` is in `claimtest`, its helpers are prefixed `nextid`, and `t.Parallel()` runs first at the top level and in each subtest |
| R-4 | held: `internal/tools/nextid.go`'s change is a format width only, with no `os.Stdout`, `os.Getenv` or `exec.Command` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: try rows sort ids as strings, `internal/state/tried.go:121,201`, `internal/outcome/studies.go:184` (74ffba8) | left |
| Not checked: `next-id` wraps to 0 at the largest uint64 (74ffba8) | left |
| Not checked: width counts unpushed local branches and stale worktrees (74ffba8) | left |
| Not checked: D-176 amends rather than supersedes D-018 §3 (74ffba8) | left |

## Findings

- no findings
