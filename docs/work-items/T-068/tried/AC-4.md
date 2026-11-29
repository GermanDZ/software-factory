---
verdict: accepted
by: GermanDZ
date: 2026-11-29
---

Measured 2026-11-29 on the 8-core Mac with a warm build cache, at the branch's tip in a scratch worktree, under heavy load (load average 36 to 139, Spotlight indexing, sys time above user time). At 65e4f22, `GIT_TRACE2_EVENT` recorded 41,529 git processes and none whose argv starts `git maintenance` or `git gc` (about 4,300 on 2026-11-19). User plus sys CPU was 724s against 666s before; with sys time inflated by the load that is within the noise, so accepted on the trace.
