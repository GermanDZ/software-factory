---
verdict: rejected
by: GermanDZ
date: 2026-11-29
bug: T-085
---

Measured 2026-11-29 on the 8-core Mac with a warm build cache, at the branch's tip in a scratch worktree, under heavy load (load average 36 to 139, Spotlight indexing, sys time above user time). At 07b2f4d, `time make test` took 2m47s (target under 60s); gatetest took 131s, mergetest 121s, claimtest 121s, prtest 111s and sessiontest 110s (target under 60s each).
