---
judge: spec
verdict: fail
sha: e9020bc01681014f407cabacc61415b8a61dfc35
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-4 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1, AC-2 |
| 5 within the vision | yes | vision's measures table already names T-081's measure |

## Findings

- 1 testable from outside, AC-1: it holds two outcomes (`factory file` writing `finding:` and `factory status` exiting non-zero on a bad form), each needing its own test; split it into AC-1 (`factory file` given a sentence ending `(finding 2026-12-01/F-3)` files an item whose frontmatter holds `finding: 2026-12-01/F-3`) and a new AC-n for the bad form.
- 4 no open call, AC-1: "`factory status` exits non-zero, naming the item" contradicts how the engine treats an item file it cannot read: `Engine.Broken` reads it `unready` with the error in a note and never fails the engine (docs/architecture/logical-view.md:115), so one bad `finding:` would stop `status` for every item; either state the outcome the engine already gives ("`factory state <ID>` reads unready, its note naming the `finding` field and the form `<date>/F-n`"), or record as a decision why this field alone fails the command.
- 1 testable from outside, AC-4: "prints what it prints at the base" has no reachable meaning (the command always reads the base); rewrite as "With no study report on the base, `factory log --outcomes` prints no study section and the rest of its output is unchanged".
- 4 no open call, AC-2: `log --outcomes` has a `--json` form (`cmd/factory/internal/cli/cli.go` usage "log --outcomes [--json]") and the item does not say whether the per-study counts appear in it; add to AC-2 "and `--json` carries the same counts per study", or put JSON in Out.
