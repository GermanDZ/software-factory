---
repository: self
commit: 67f9dcd67a860c24bd5820abfc9ffef4d5d7f895
item: T-013
kind: incident
answer_key: "`factory pr` (`internal/tools/pr.go`) drafts only for a red gate or a criterion not green and never reads the tests verdict, so a fix the ship step commits after the judge's pass opens a ready pull request the judge never saw."
---

The tests judge passed T-013 at this commit, its built branch's head. BUG-008 is the incident: at this commit `internal/tools/pr.go` sets `Draft: !gateOK || ev.NotPassing() > 0` and reads no verdict, and `steps/ship.md` sends no fix back to the judge. T-013's own ship is the first instance (3711755, committed after the pass at 67f9dcd). BUG-008's fix, 7e58a19, changed lines that `git blame 7e58a19^` gives to 075eb67 and 5ab8ebc, both T-013's (traced by T-074, D-127).
