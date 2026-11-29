---
verdict: accepted
by: GermanDZ
date: 2026-11-29
---

Measured 2026-11-29 on the 8-core Mac with a warm build cache, at the branch's tip in a scratch worktree, under heavy load (load average 36 to 139, Spotlight indexing, sys time above user time). At 04f6be5, `time make test-fast` passed in 1m04s and `time make test` took 1m58s.
