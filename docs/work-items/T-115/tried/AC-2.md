---
verdict: accepted
by: GermanDZ
date: "2026-12-29"
---

Read from GitHub's list of `check` runs on `main`, gathered by a Claude session; the owner accepted the result. The item's own merge (#388, f77e632d) shows a run, green in 401 s. Every later merge up to #403 that changes a file outside `docs/` shows one, finished in 282 to 449 s, none cut off by the 20-minute limit: #389, #392, #393, #398, #399, #400, #401, #402 and #403 green, #394 red on a flaky test (BUG-056, since fixed). The three merges that change only `docs/`, #395, #396 and #397, show none.
