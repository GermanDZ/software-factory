---
judge: spec
verdict: fail
sha: 37b281cb0795b87e258f227598fd35fc4a1d2ae5
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-4 |
| 2 one session's worth | no | kind: chore; Scope |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1, Scope, Notes |
| 5 within the vision | yes | |

## Findings

- 2 one session's worth, `kind: chore`: the item is two separate changes (an in-process entry point for `run` with every test helper moved to it, and batched git reads across `internal/state` and `internal/adapter`), and it counts on a plan to split and size them, but a chore skips the plan (docs/process.md:42, design.md:104; the engine routes a claimed chore with no plan to build, `internal/state/state.go:641`), so no session ever writes `docs/work-items/T-062/plan.md`; smallest rewrite: set `kind: feature` so sf-plan runs and can stage the two changes (stage 1 in-process entry point, AC-2/AC-3; stage 2 batched git reads, AC-1), or split the item into two chores, one per change, each with its own criteria.
- 4 no open call, AC-1 "The plan records both counts", Scope "The plan lists them", Notes "the plan measures the count at `origin/main` first" and "The plan lists the package-level variables": each names the plan as where a call or a measurement is recorded, and as a chore it gets none, so the baseline count, the list of tests kept on the binary and the list of package-level variables have no home; smallest rewrite: with `kind: feature`, keep them as they are; staying a chore, say where each goes instead (the baseline count as a constant in the AC-1 test with a comment naming `origin/main`'s sha, the kept-on-binary tests and the package-level variables in the ship notes).
- 1 testable from outside, AC-1: "print the same output byte for byte" does not say the same as what (as `origin/main`'s binary on the same fixture, or as the run without the wrapper), and a test at the tip cannot run `origin/main`'s binary to count its `git` calls; smallest rewrite: "…start at most half as many `git` processes as the baseline count measured at `origin/main` on the same fixture and written into the test, and print byte for byte the output `origin/main`'s binary printed on that fixture, kept as a golden file."
- 1 testable from outside, AC-4: `make check`'s conformance test checks packages, states, steps, fields and links, not that a view names the in-process entry point or the batched git reads (D-008 §4), so "`make check` passes" does not reach that clause; smallest rewrite: keep "`make check` passes at the branch's tip" and state the naming as its own reachable outcome, e.g. "`grep` finds the entry point's name in `docs/architecture/process-view.md` and `cat-file --batch` in the view that describes the engine's git reads", or drop the naming clause and leave it to D-008's rule.
