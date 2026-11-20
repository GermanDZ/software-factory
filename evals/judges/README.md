# Judge eval cases (T-056)

A judge is measured against past incidents and clean merges. Each case is one directory:

```
evals/judges/<judge>/<set>/<case>/case.md
```

- `<judge>` is one of the four judges: `spec`, `questions`, `tests`, `owner`.
- `<set>` is `tune` or `test`. A case name appears in one set only, for a judge.
- `case.md`'s frontmatter:
  - `repository`: `self` (this repository) or a git URL or path.
  - `commit`: the 40-hex commit the judge judges: for the tests judge, the built branch's head before the fix; for the spec judge, the commit holding the item file before its revision.
  - `item`: the item's id, or `D-NNN` for the owner judge on a decision.
  - `kind`: `incident` (a later `fix` commit or `BUG-` item names this item as the cause) or `control` (merged, and nothing names it since).
  - `answer_key`: incidents only, one sentence, written fresh: the defect a judge should have named.
  - optional `base` (the base's commit; default the commit's merge-base with the source's default branch) and `branch` (default `eval/<ID>`).
- The body is free text: why the case, where the defect is, what names it as the cause.

`make check` fails, naming the directory, on a missing or bad field, an unknown judge or set, or one case name in both sets (`tools/process/judgeevals_test.go`).

## The sets are kept apart

A session that edits a judge's rubric reads `tune` cases and `tune` reports only, never `evals/judges/*/test/`. `test` is run once a rubric change is ready, to report a number the edit was not fitted to, as the benchmark's holdout is kept from the sessions it measures (D-019 §4). The engine enforces none of this (D-001); `make judge-eval` opens only the set it is asked for.

## Picking a case

An incident is a merged item that a later `fix` commit or `BUG-` item names as its cause (`factory log --outcomes`, or the `BUG-` item's text). A control is a merged item with no such fix since. A case whose commit's tree already holds `evals/judges/` is skipped by the tool, since its judge could read the answer keys.

Candidates not yet cases: T-014, whose `runTools` race BUG-018 fixed, once something records T-014 as BUG-018's cause; T-053, T-063, T-065, T-066, T-068 and T-069 as further controls.

A case pointing at another repository holds only its URL, its commit and its fresh answer key; whether such a case is committed here is asked by the item that adds it (D-005 §3).
