---
verdict: accepted
by: GermanDZ
date: "2027-01-01"
---

`make test-times` at the default `TEST_P` and `TEST_PARALLEL`, with a fresh `TMPDIR` for each run and `GOCACHE` on the factory's scratch volume, run by a Claude session at the owner's request on 2026-12-31, 16:43 to 17:33. Before is 74026a66, the first parent of T-123's merge; after is a12e3de1, the merge. Before: 371.5 s, 362.9 s, 370.9 s, median 370.9 s. After: 360.3 s, 362.0 s, 365.0 s, median 362.0 s. The median after is under the median before plus the spread of the runs before (8.6 s), 379.5 s. The 8.9 s between the medians is about that spread, so it shows no slowdown and is no proof of a gain. The owner accepted the result.

Order: before, after, after, before, before, after, none left out, with both commits' test binaries built first. Every run passed. The Mac was quiet, not strictly idle: the owner's apps were open, each run began with a one-minute load between 2.0 and 2.7, and it was on battery throughout, from 64% to 45%.
