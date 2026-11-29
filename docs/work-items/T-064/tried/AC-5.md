---
verdict: rejected
by: GermanDZ
date: 2026-11-29
bug: T-085
---

Measured 2026-11-29 on the 8-core Mac with a warm build cache, at the branch's tip in a scratch worktree, under heavy load (load average 36 to 139, Spotlight indexing, sys time above user time). At 34faff0, `time make test` took 2m27s (target under 60s); gatetest took 106s, mergetest 96s, prtest 90s, claimtest 88s and sessiontest 86s (target under 30s each).
