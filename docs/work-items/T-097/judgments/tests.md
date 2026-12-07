---
judge: tests
verdict: pass
sha: d3a0e8c2186d53918f64a1518021e0327d5553de
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/overrule_test.go:71` `TestOverrule` "T-097 AC-1: …" | `--- PASS` (1.12s); `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 1.601s`; On base: red (fails), `unknown command "overrule"` |
| AC-2 | `cmd/factory/claimtest/overrule_test.go:115` "T-097 AC-2: …" | `--- PASS` (1.26s); On base: red (fails) |
| AC-3 | `cmd/factory/claimtest/overrule_test.go:142` "T-097 AC-3: …" (four subtests, a fresh fixture each) | `--- PASS`; On base: red (fails), each subtest's stderr `unknown command` lacks the wanted message |
| AC-4 | `cmd/factory/claimtest/overrule_test.go:171` "T-097 AC-4: …" | `--- PASS` (0.35s); On base: red (fails) |
| smoke | `make smoke` | `smoke: pass` |

How each test reaches the system. All four run the factory command in-process through `cli.Run` (`toolsRun(bin, …)`) on a real bare origin and clone, and read the result from git, not from what the test passed in:

AC-1: reads the pushed branch with `ls-remote`. It checks that the branch is one commit whose parent is `origin/main`, and that `diff --name-status` shows exactly D-1 modified and D-2 added. It checks D-2's lines, and that `diff -U0` of D-1 holds only the first status line, proposed to superseded. The fixture's quoted second `**status**: proposed` line survives.

AC-2: reads `status --all --json` before the overrule, before the merge and after a real merge pushed to the origin.

AC-3: its subtests check the exit code, the stderr wording and that the origin holds `main` alone.

AC-4: runs `--help`, `overrule --help` and `overrule -h`.

Every criterion is red on the base. The base has no `overrule` command, so each test's assertion fails there; the tests do not merely fail to build.

Also run, all `ok`: `go test -count=1 ./cmd/factory` (`TestHelpFlags`, which now covers `overrule`), `./internal/dashboard` (`TestDashboardSteers`' overrule, now also checking the commit subject, Context and Consequences lines, so the move kept the dashboard's text), `./internal/tools` and `./tools/process` (architecture, scenarios and conformance). `make lint` is clean.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held. `overrule_test.go` sits in `claimtest`, the group that holds `overrule` in the development view. Its helpers are prefixed `overrule…`. `TestOverrule` and every subtest call `t.Parallel()` first, and the gh fakes reach the command through the env passed to `factorytest.Run`, never `t.Setenv`. |
| R-4 | held. `cli/overrule.go` prints on `p.stdout` and fetches with `environ.Command(p.env, …)`. `tools.Overrule` opens the pull request through `OpenPR(e.Root, o.Environ, …)`. Its `user.name` read is a git child through `git.go`, which keeps the process's environment as the package map allows. The bare `exec.Command("git", …)` the dashboard used for it is gone. There is no `os.Stdout` or `os.Getenv` under the rule's paths. |

## Diff checks

**Decisions.** D-178 is added and is accepted by the owner judge (verdict `docs/decisions/judgments/D-178.md`). It refines D-065 §4 without editing it, and no accepted decision is changed.

**Docs.** The development view has the command's row, the `internal/tools` overrule names and the dashboard row naming `tools.Overrule`. The process view's dashboard paragraph names the command too. Scenario T-097 quotes tests that exist, and `docs/gotchas.md` has the overrule's traps. The physical view's dashboard line still holds as written.

**Item status.** `in-progress`, which claims no more than the tests show.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: an overrule does not look for an unmerged `docs/<D-n>-judge` branch, so the judge's and the overrule's status edits conflict on merge (ship-notes, before d3a0e8c) | left |
| Not checked: `NextID` reserves nothing, so two concurrent overrules can write the same `D-n` (ship-notes, before d3a0e8c) | left |

## Findings

- no findings
