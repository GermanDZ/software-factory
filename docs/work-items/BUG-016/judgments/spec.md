---
judge: spec
verdict: fail
sha: 16fa946d7b9cecb73cd6e995d614b8dda4852b69
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3; Why, second paragraph |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | yes | |
| 5 within the vision | yes | |

AC-1 and AC-2 are reachable from outside on a fixture repository, and each states one outcome. Scope names what changes and what does not; the call about done items pinning other items is drafted in Notes; nothing touches docs/vision.md's scope.

## Findings

- 1 testable from outside, AC-3: it describes a T-057 file that does not exist. `origin/docs/T-057-pilot-item` (4d4f843) keeps "GPX import item" in T-057's title ("its T-008 while no GPX import item is open") and keeps `depends_on: [T-038]`, naming T-058 only in Notes ("not in `depends_on`, which T-038 AC-2 pins to T-038 alone"). So "as origin/docs/T-057-pilot-item writes it (title without \"GPX import item\", `depends_on` naming T-058)" contradicts itself, and a test cannot set up both halves. Smallest rewrite: "AC-3 `go test ./tools/process -run TestBugbunnySimIsTheFirstAdoptTarget` passes on `origin/main`, and on a clone of it with one more commit that sets T-057 `in-progress` (or `done`), drops \"GPX import item\" from its title and sets `depends_on: [T-038, T-058]`". Or drop the parenthetical and point at PR #145's head without describing it.
- 1 testable from outside, Why (second paragraph): "that branch also makes T-057 wait on T-058, which turns `depends_on` into `[T-038, T-058]`" is not what the branch does. It left `depends_on` alone because of this test. Rewrite it as "that branch would make T-057 depend on T-058 but cannot, since `[T-038, T-058]` leaves the test with zero pilots, so it names T-058 only in Notes". AC-3's setup comes from this sentence, so the two must agree.
