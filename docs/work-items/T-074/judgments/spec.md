---
judge: spec
verdict: pass
sha: 634f8e9d128fefbe7da6aefeb2329bd2477f645f
step_hash: 39a04210de02
release: v0.1.1-0.20261122123413-0d363c3c4c96
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are checked by a tools/process test over `evals/judges/tests/` files against a pinned id list and the four named existing cases; AC-3 is `make check` |
| 2 one session's worth | yes | tracing BUG-001 to BUG-019 and writing a handful of case files and one test |
| 3 scope in and out | yes | Scope's In and Out |
| 4 no open call | yes | answer keys, placement, controls, untraceable BUGs and the too-few-incidents stop are drafted in Notes as agent's choices |
| 5 within the vision | yes | vision M3: the tests judge is measured against the bugs that mattered (D-076 §2(c), T-051) |

Notes for the build (not findings): AC-2's "ordered by item id" is read as the ids' string order (so `BUG-` ids sort before `T-` ids); `factory log --outcomes` on this clone reads many items with TESTS `pass` (BUG-006 onward, T-003 onward), so AC-1's two incidents look reachable. The AC-1 clause that a case's `commit` is the head the tests judge passed can be checked from git, as a tests verdict whose `sha:` is that commit; the test may check it, though AC-1 only requires the two named failures.
