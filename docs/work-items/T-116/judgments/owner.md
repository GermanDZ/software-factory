---
judge: owner
verdict: person
sha: 6f92daa02e6b5f0322a47859f885282e4bdc9aca
step_hash: 27e52b541fa5
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: high
---

## Reasons

- Option 6, pass it to a person. AC-1 and AC-2 (`docs/work-items/T-116.md:10-11`) each need an artifact only a person can produce, and that is T-051's case. Each report comes from one command longer than a session's 600000 ms foreground limit: 5482 s for ShareShed at `v0.1.0`, and 27 to 35 minutes for the judge evaluation at `v0.2.0`. A session may not run either in the background. D-211 §1, accepted in this session, gives both runs to a person. The runs also spend about 40 USD on the person's account, from their terminal (D-054 §2 case 4, paying). The owner judge approved that amount on 2026-12-17, but only a person can spend it.
- Not option 2 (rewrite the criteria). All three stops (brief, "The rounds"; `stop.md`) find the same thing: neither `v0.3.0.json` file is on any ref. That is the wait for the person, not a defect in the criteria. Narrowing them to AC-3 would let the item read done with the release's two reports missing, and those reports are its Why (`docs/vision.md:56`, as the item cites it). A test that passes with the files missing would prove nothing.
- Not option 1 or 3 (build again, re-plan). The build did not misread anything. It already built AC-3, the retrospective, its test, D-211 and the README notes (72dea8c, `stop.md`). A fourth build would stop on the same finding.
- Not option 5 (park). The item's Why still holds and no other item covers it (T-117 and T-128 are for the next release, per the item's Scope). Parking would hide the item from the person's queue, which is where it needs to be.
- I did not edit the item file, so `stop.md` stays current and the `person` verdict committed after it reads `needs-person` (D-138 §4). The item's branch also holds D-211's verdict, judged in this session (`docs/decisions/judgments/D-211.md`).

## Doing

T-116's build has built AC-3 (the 2026-12-17 retrospective and its test) and stopped three times. The two `v0.3.0` reports that AC-1 and AC-2 read are not on the branch, because only a person can run them.

## Options

- Run both paid runs at `v0.3.0` (about 40 USD, roughly 2 hours) and commit the two `report.json` files onto the item's branch; the build then resumes for AC-1 and AC-2.
- Park T-116 (`status: parked`) until you have time for the runs, leaving the branch and AC-3's work as they are.
- Drop the paid runs for `v0.3.0`: tell the factory to narrow T-116 to AC-3 and leave this release without a benchmark or judge-eval report.

## Recommendation

Run both now. The release is tagged and the spend is approved at the default budgets (`v0.1.0` cost 32.13 USD, `v0.2.0`'s judge-eval 6.57 USD). Everything else is already built, and the vision reads the benchmark per release. From the repository root, run `git worktree add --detach ../software-factory-bench/v0.3.0-src v0.3.0`. In that worktree, run `make bench B=shareshed BUDGET=80 O=<a new directory outside both checkouts>`, then `make judge-eval J=tests SET=test BUDGET=20 O=<another>`. Copy each `report.json` byte for byte to `benchmarks/shareshed/reports/v0.3.0.json` and `benchmarks/judge-eval/reports/v0.3.0.json` on branch `chore/T-116-a-shareshed-report-and-a-judge-evaluatio`, then commit and push.

## Blocked

T-116's AC-1 and AC-2: the `v0.3.0` ShareShed and judge-eval reports, and so the item's merge, wait on your two runs.

## Read

- `CLAUDE.md`
- `docs/process.md` §3 (in the brief)
- `docs/work-items/T-116.md` (in the brief; Notes, lines 25-32)
- `docs/work-items/T-116/stop.md`
- `docs/work-items/T-116/judgments/owner.md` (the earlier `answered` verdict of 2026-12-17, replaced by this one)
- `docs/decisions/D-211.md` (judged in this session)
- `docs/decisions/judgments/D-138.md` (head only, for the verdict's form)
- D-054, D-030, D-138, D-047 (in the brief)
