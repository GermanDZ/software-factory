---
verdict: accepted
by: GermanDZ
date: "2026-12-28"
---

`make test-times` at the default `TEST_P` and `TEST_PARALLEL`, with `TMPDIR` and `GOCACHE` on the factory's scratch volume, run by a Claude session at the owner's request; the owner accepted the result. Before is 48e51b11, the first parent of T-144's merge; after is bddd8349, the merge. Before: 309.1 s, 280.0 s, 263.5 s, median 280.0 s. After: 280.7 s, 279.1 s, 271.2 s, median 279.1 s. The median after is no worse than before, within the spread (45.6 s before, 9.5 s after); the 0.9 s between them is noise, not a gain.

Order: before, after, after, before (left out), before, after, then the replacement before run. Two before runs are left out: one of 299.0 s in which `TestProxyStop` (`internal/sandbox`) failed, and one the Mac slept through, stopped. The machine was not strictly idle: the owner's apps were open and macOS background services were busy at times; it was on battery at the start of the first three runs and charging at the start of the later ones.
