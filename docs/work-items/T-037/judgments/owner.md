---
judge: owner
verdict: answered
sha: 66e5620da537545cc64473179619e29f46e644b6
---

## Reasons

- The spec judge kept the item for the owner on point 5 only (judgments/spec.md, "5 within the vision"): a `[tried]` criterion no test names (AC-1, AC-4) and `try` rows in the person's queue (AC-5 to AC-7) change docs/vision.md:40 (out of scope, "Stopping for a human") and docs/vision.md:54 (success measure, "Items and decisions waiting on a person"). Both are scope and a success measure, which D-054 §2 makes the owner judge's.
- None of D-054 §2's five cases holds: a person's try deploys nothing (case 1; the item ships on the merged work and does not deploy it), deletes no data (2), sends nothing outside the repository (3; accept and reject are a branch and a pull request in the repository, T-033 AC-4's rule), pays nothing (4), and exposes nobody (5; the record is who, when and one sentence). So both questions are answered here, as the agent's choice.
- Question 1 (a merged item carrying a criterion no test names), answered yes, bounded: the item's Notes, first bullet, now reads "Answer taken" with the bound (visible in the evidence, the pull request and the queue until a person closes it; the tests judge fails a mark on a criterion a test could reach) and a draft decision the build records. docs/process.md §2's rule still holds for every criterion a test can reach; the three alternatives the item's Why lists hide the gap instead.
- Question 2 (the queue and the vision's lines), answered as the item recommended with one change: the "Stopping for a human" line gains the try, which waits after the merge; the 1-in-5 measure stays as written for `needs-person` rows, and a new measure row counts `try` rows apart, reported per release with no target. A target was not set because no repository has tried rows yet; the count is what makes a later one possible. Notes' second bullet carries the exact rewrite and a draft decision.
- Scope gains one bullet naming docs/vision.md's two lines and docs/process.md §2 as the build's to change, in the commits that ship AC-1 and AC-5, so a plan reads them as work and not as an open call.
- Nothing else in the item changed: the criteria, the other draft decisions and the size note stand, as the spec judge asked. The item goes back to the spec judge.
- Only docs/work-items/T-037.md and this verdict changed.

## Read

- CLAUDE.md (in the brief)
- docs/process.md §3 (in the brief)
- docs/work-items/T-037.md (in the brief)
- docs/decisions/D-035.md, D-004.md, D-054.md, D-008.md, D-001.md, D-082.md (in the brief)
- docs/work-items/T-037/judgments/spec.md (named by the brief as the file that says which judge kept it)
- docs/vision.md lines 36 to 58 (cited by the spec judge's finding, :40 and :54)
- docs/work-items/T-032/judgments/owner.md on origin/main, for the verdict's form only
