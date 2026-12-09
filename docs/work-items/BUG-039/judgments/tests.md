---
judge: tests
verdict: pass
sha: 2f754adf355ca9a67bfee841beb09af711237013
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/held_test.go:82`, `:108`, `:128`, `:203`, `:207`, `:249` | `ok github.com/GermanDZ/software-factory/internal/runner 3.092s`; On base: red (does not build). With the hold read, `:82` and `:249` would still fail on base (base picks BUG-1 first), and `:108` would fail (base starts BUG-1's session). `:128`, `:203` and `:207` guard against over-holding and describe behaviour the base already had (no start line held anything). |
| AC-2 | `internal/runner/held_test.go:142` | `ok github.com/GermanDZ/software-factory/internal/runner 3.092s`; On base: red (does not build). Base behaviour too, since the base never held an item. The test reaps the pid (`cmd.Wait`) and also asserts no hold line is printed, so it would fail if a dead pid still held X. |
| AC-3 | `internal/runner/held_test.go:160`, `:227` | `ok github.com/GermanDZ/software-factory/internal/runner 3.092s`; On base: red (does not build). With the hold read, it would still fail on base (`Step` ran the session and wrote lines). `:227` proves the second read, which comes after the claim and the worktree. |
| smoke | `make smoke` | `smoke: pass` |

The tests drive `runner.Run` and `runner.Step` on a real temporary git repository, with a real `sleep` process as the live pid and a fake `claude` that counts its sessions. They assert on the run log and the output the runner itself wrote, not on fixture values. `factory step` (`cmd/factory/internal/cli/cli.go:392`) and `factory run` call these same functions. A `HeldError` reaches the person as `factory: <ID> is held by pid <n>…`.

Review rules:

| Rule | Holds |
|------|-------|
| R-4 | held: the new code prints only through `r.logf` (`r.Out`). It reads no environment and starts no child; `os.Getpid` and `syscall.Kill` read no process-wide output or env. |

Other checks: D-194 is a new decision, and no accepted decision was edited. The process view (the hold, the run log's readers, the known limits), the logical view and the development view are updated. The scenario `docs/architecture/scenarios/BUG-039.md` is added. The item's `status: in-progress` claims nothing past the tests. `again` is cleared before `Step`, so a hold met on a 429 rerun falls back to a fresh pick. A refused step counts toward no `--max` and keeps the back-off.

The two lines in `ship-notes.md` under `## Not checked` (a reused pid or a zombie holds the item; the window between the read and the append) were left there by the build, not by an earlier tests round. D-194 §2 and the process view record both as accepted limits. I do not raise them again.

## Findings

- no findings
