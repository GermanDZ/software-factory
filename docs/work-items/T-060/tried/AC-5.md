---
verdict: rejected
by: GermanDZ
date: 2026-11-29
bug: T-085
---

Measured 2026-11-29 on the 8-core Mac with a warm build cache, at the branch's tip in a scratch worktree, under heavy load (load average 36 to 139, Spotlight indexing, sys time above user time). At 5ffd27f, `time make test` took 2m54s (target under 60s) and `internal/runner` 115s (target under 30s).
