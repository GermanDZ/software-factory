---
judge: spec
verdict: fail
sha: 4cc2de17611b8d8414a2e982b4ee38616ccdbf3c
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 (AC-1 holds: a line of `docs/vision.md` a test here reads) |
| 2 one session's worth | yes | one vision row and one filed item file |
| 3 scope in and out | yes | Scope's two "Here" bullets and its "Not in scope" list; the title now says what this item delivers |
| 4 no open call | yes | Notes "Answered (finding 4, done condition)": T-038 ends with the row and the filed item; the run and any `fix(adopt)` are the pilot item's, drafted in Notes |
| 5 within the vision | yes | D-084 §1 (accepted) makes the measure change; the row stays a target until bugbunny-sim's adapter and adoption decision exist |

## Findings

- 1 testable from outside, AC-2: the criterion names output `factory status --json` does not give. Its rows carry `id`, `title`, `state`, `next`, `waiting` and the like (`internal/state/state.go:100-124`), but no `depends_on` field, and `pending` is a frontmatter `status:`, not a derived state (`internal/state/state.go:30-46`; a pending item with an undone dependency reads `blocked`, and once T-038 is done it reads `ready` or `unready` with no dependency shown at all). So no test can check "pending" or "`depends_on` is `[T-038]`" in that output, and what it can check changes when T-038 merges. Smallest rewrite: state it on the file the build commits, e.g. "AC-2 a new item file under `docs/work-items/`, added by a `docs(T-038)` commit, reads `status: pending`, `kind: chore`, `milestone: M2`, `depends_on: [T-038]`, a title naming adopting bugbunny-sim with `factory adopt` and merging one GPX import item with `factory run`, and the criteria listed in Notes \"Pilot item\"; `factory status --json` on the branch lists it with no parse error"; or, if the status output is kept, "lists it as `blocked` with `waiting: [\"T-038\"]`" (true only while T-038 is open, which the test on the branch is).
