---
judge: spec
verdict: fail
sha: 785e79c3889e7a1017281549f2d7a3e2bcdcd283
step_hash: 39a04210de02
release: v0.1.1-0.20261120184913-bbde514cfe71
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1, AC-2, AC-3 |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-1: `gate` holds only for "a passing `gate.md` whose sha is the merged head", but `factory gate` commits its record after the run, so the record's `sha:` is always the parent of the merged head (PR #190: `gate.md` reads `sha: 4bb9161`, and the merged head is the record's commit `277ee65`), so `gate` can never hold; rewrite it as "a passing `gate.md` current at the merged head by D-021 §4's rule (the one `factory pr` uses for `factory/gate`)".
- 4 no open call, AC-1: "in the span" names a span that `factory log --outcomes` does not have (it takes no range flag and reads the whole base, D-025); say which commits are meant (every first-parent commit of the base, or one given by a new flag named in the AC), and if a flag is new, name it and how it is set.
- 4 no open call, AC-1/AC-2: today a row is an item the base holds as done (D-025 §2), and AC-2 lists commits with no item, so the rows become first-parent commits; this changes D-025 §2 and is not recorded. Add a draft decision to Notes that says whether VERIFIED is a new per-merge table beside the item rows or replaces them, how a merge is tied to an item (the item files the merge changes, its pull request's branch), and therefore which `<items_dir>/<ID>/` holds the `gate.md`, `tests.md` and ship-notes it reads.
- 4 no open call, AC-1: `tests` asks for a verdict "current at the merged head", the opposite of D-025 §5, which takes a pass whether or not it is current because the gate's base merge makes most passes stale; as written, `tests` would almost never hold. Either use D-025 §5's rule, or keep "current" and record in Notes why it differs from D-025 §5 and that it leaves most merges without `tests`.
- 4 no open call, AC-1: "the merged head" is not defined for a rebase or fast-forward merge (D-025 §3), or for a direct push (AC-2); define it, e.g. the merge commit's second parent, or the commit itself when it has a single parent.
- 1 testable from outside, AC-3: rework is D-025 §4's fix commits naming an item's id, so a merge with no item (AC-2's outage fix, a decision's judge branch) can never be reworked, and the `none` line's rework count does not measure what Why asks for; say what a no-item merge counts as (never reworked, with the line saying so, or reworked by some rule named in the AC), so a test can assert the `none` line's numbers.
- 1 testable from outside, AC-1: `verify` holds on "a `## Verify` section reading pass", but T-048's section is free text holding what was driven, what was seen and `pass` or `fail`; say how pass is read (e.g. a line that is exactly `pass`, or its last word), as `pr` reads it for T-048's AC-3.
