---
judge: owner
verdict: answered
sha: 8a8bac9966c833161812ea32dde29ca85c7a2282
step_hash: b6c06acd4a4f
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: high
---

## Reasons

- The question the spec judge kept (`docs/work-items/T-111/judgments/spec.md`, Findings), whether a pull request that changes the checks waits for the owner to merge it, is none of D-054 §2's five cases: nothing is deployed, deleted, sent, paid or exposed. It changes the vision's scope, which D-054 §2 gives to this judge.
- Answer taken: yes, for the `checks:` paths only. The gate runs the branch's own copy of these files (D-117, Context), and the one reader of a loosened check is a judge on the builder's model. M3 in `.claude/factory.yml` is that these checks sit out of the change's reach.
- The case against it is the owner's wish to leave the loop (D-054, Accepted by). The cost, recounted for this verdict: 85 of 382 merges on `origin/main` changed a path of the widened list, 21 of the last 100; without docs-only merges, 83 of 194 and 21 of the last 62. So about one code pull request in three waits, more than the spec verdict's 1 in 5 suggests. The draft decision gives both figures and the one-line way to narrow it. The line goes on to other items meanwhile (D-151 §4).
- D-117's "Not taken" line on drafting is answered in the draft decision: the hand-off is the repository's gate exit, which D-151 added later, not the engine's rule; superseded for this repository, with D-054 §6 for these pull requests.
- Vision finding: Scope now has the build amend the Out of scope line in the commit that adds the decision.
- `make` finding: confirmed by running it, a recipe that exits 3 gives `make` exit 2. Scope now names a script run directly.
- AC-1 finding: split as the judge proposed; the `[tried]` criterion is now AC-4.
- Added AC-2, which the spec judge did not ask for. The adapter is read from the base, but `sh tools/gate/gate.sh` would run the branch's copy, so a branch could switch the hand-off off in the change that needs it, and branches older than this item would have no script to run. The command form in Notes was tried with `cat` in place of `git show`: it kept exit 3 on a pass and 1 on a failed check. The `git show` form itself was not run.
- Corrected a false note: this item's own pull request is not one the owner reads, since the base's adapter still names `make check` when it ships.

## Read

- `CLAUDE.md`
- `docs/process.md` §1 to §6 (§3 in the brief; the rest for where the rewrite reaches)
- `docs/work-items/T-111.md`
- `docs/work-items/T-111/judgments/spec.md` (names which judge kept the item)
- D-001, D-054 and D-151 (in the brief)
- `docs/decisions/D-117.md` (cited by a finding)
- `docs/vision.md`, Out of scope and Success measures (cited by a finding)
- `docs/reviews/2026-12-09.md` (cited by the item)
- `.claude/factory.yml`, `Makefile`, `internal/tools/checks.go`, `internal/tools/merge.go` (cited by the item)
- `internal/tools/gate.go`, and parts of `internal/tools/basegate.go`, `internal/tools/shell.go` and `internal/state/state.go` (how the gate command runs and which copy of it)
- `tools/process/checks_test.go`, `tools/process/fastcommand_test.go`, `tools/process/mergeself_test.go` (what pins today's adapter)
- `docs/work-items/T-130/judgments/owner.md` and `docs/work-items/BUG-024/tried/AC-4.md` (form, and the hand-off as tried)
