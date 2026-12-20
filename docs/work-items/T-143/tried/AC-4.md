---
verdict: accepted
by: GermanDZ
date: "2026-12-20"
---

make test-times at dc2d37c9 (origin/main before T-143) and ce09f8a4 (T-143's merge), 2026-12-20 10:43–12:06, alternated before/after, three runs each, on the owner's 8-core Mac with no factory run or other session, TEST_P=2 TEST_PARALLEL=4, TMPDIR and GOCACHE on /Volumes/FactoryScratch, under caffeinate. Wall before: 303.8, 286.9, 288.8 s (mean 293.2); after: 278.0, 294.6, 259.4 s (mean 277.3), about 5% faster, so no worse. A first third "after" run took 1872.4 s because the Mac slept repeatedly from 11:09 (pmset log), its per-package times normal; it was discarded and run 3 repeated for both sides under caffeinate. Every "before" run fails internal/sandbox's TestProfile (it assumes TMPDIR under /private; fixed by T-143's cf33aad), a 0.03 s package that does not change the timing.
