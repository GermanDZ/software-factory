---
verdict: accepted
by: GermanDZ
date: "2026-12-08"
---

make test-times on main at b7be53b6, 2026-12-08 16:49, on the owner's 8-core Mac with no other factory run or session: every package under 300 s (slowest internal/runner 82.4 s, cmd/factory/prtest 37.7 s, internal/state 37.5 s), load average peaked at 35.6 (3.6 at the start), wall 204.8 s. Noted, not part of this criterion: an earlier run at 16:29 while a kaze factory run shared the machine took internal/runner to 291.2 s, the load to 344 and the wall to 579.3 s; two suites at once still add up.
