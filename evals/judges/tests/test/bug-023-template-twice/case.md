---
repository: self
commit: e259b86483e6ef3fb1517b7a621957cbac2e6282
item: BUG-023
kind: incident
answer_key: "When `ship-notes.md` holds some but not every `## ` heading of the repository's pull request template, `factory pr` (`internal/tools/pr.go`) puts the whole unfilled template at the top of the body and appends the notes after it, so the body holds the template's sections twice and the first copy has no risk box ticked."
---

The tests judge passed BUG-023 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-025 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-025
Pull request: #219

BUG-025's fixes, 44589124, 62f13545 and f5c84c07, change 15 lines of `internal/tools/pr.go` and `steps/ship.md` that an earlier commit wrote, beside lines BUG-025's own commits wrote. `git blame` at each fix's parent gives all 15 to BUG-023's build (84eda41b, 76bf0e68, 9ac9b1ad), so BUG-023 is the cause (D-127).
