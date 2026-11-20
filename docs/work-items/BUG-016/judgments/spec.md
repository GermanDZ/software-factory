---
judge: spec
verdict: pass
sha: 5c393508067859cd54ffa29cb71111bf2b8a2d4e
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | Scope |
| 4 no open call | yes | Notes |
| 5 within the vision | yes | |

The revision fixes both earlier findings. AC-3 now describes a T-057 commit a test can make on a clone of `origin/main` (`in-progress` or `done`, no "GPX import item", `depends_on: [T-038, T-058]`), and the Why's second paragraph says what PR #145 actually does: it names T-058 only in Notes. The two agree.

AC-1 and AC-2 each give one outcome of the check, pass or fail naming the fault, on a fixture repository. The Scope's way of finding the pilot (the one `docs(T-038)` commit that adds a single `docs/work-items/*.md` file besides T-038's own) matches the history on `origin/main`: only 3ef8684 fits, and it adds `docs/work-items/T-057.md` alone. A fixture commit that adds the item plus another file is still found, so AC-2's "adds anything besides the item file" case fails on the asserted content and not because no pilot was found. Scope says what changes (the subtest and its `factory status --json` part) and what does not (T-038's and T-057's files, other tests). The call that a done item's test checks only its own commits is drafted in Notes and goes into a decision and a gotcha at build. The fix is to this repository's own tests and stays inside `docs/vision.md`'s scope.
