---
tests: [cmd/factory/mergetest/origins_acceptance_test.go]
---

AC-1: `TestOutcomesOriginsAcceptance/T-131 AC-1 …` runs the built binary's `--offline log --outcomes` on three fixture bases and reads the last non-empty line's counts of issue, finding and neither. Base 1 has six done items: three name an issue, one of them (T-1) given its issue after its merge, so the base's copy is the one read; one names a finding; one names both, which counts as a finding; one names neither. Pending, parked and in-progress items that name an origin are left out. Want 3, 2, 1, summing to the `rows` in `--json`. Base 2 is the study fixture: the line comes after the STUDY table, with 0, 1, 1. Base 3 has no done item: the line is still printed, with 0, 0, 0.
AC-2: `TestOutcomesOriginsAcceptance/T-131 AC-2 …` decodes `log --outcomes --json` and the global `--json log --outcomes` on the same bases. It checks that `origins` is an object with exactly the keys `issue`, `finding` and `neither`, each an integer, with values 3/2/1, 0/1/1, and 0/0/0 when there is no done item (present, not dropped).
