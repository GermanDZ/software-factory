---
judge: spec
verdict: fail
sha: 2bbe54ea727ce9d1d1647323a2aa185ac5c45017
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1's "none" |
| 2 one session's worth | yes | one body section in `internal/tools/pr.go` beside Tests judge, and the views; AC-2 adds nothing to `Draft` |
| 3 scope in and out | yes | Scope's bullets; the last names what is left out (accepting, a model's summary, drafting for a proposed decision) |
| 4 no open call | no | Scope's first bullet and AC-1: the one-file `decisions` form, the diff's base side |
| 5 within the vision | yes | the pr tool, GitHub and forge none; derived, ungraded, blocks nothing (D-001, D-005 §4) |

AC-2 holds as written: the listing and the pull request's ready state can both be read from a fake forge or from `shipped.md`.

## Findings

- 1 testable from outside, AC-1: "it says none when there are none" can mean that the branch changes no decision or that the adapter declares no `decisions`, and Scope's second bullet ("the repository declares none") has no criterion. A test cannot tell which of the two texts AC-1 asks for. Smallest rewrite: in AC-1, say the section says no decision changed when the branch adds or changes none, and says the repository declares no decisions when the adapter has no `decisions`, so both cases are criteria.
- 4 no open call, AC-1 and Scope's first bullet: the adapter allows `decisions` to be one `.md` file with a `## D-NNN` heading per decision (`internal/adapter/adapter.go:41-43`), but the item covers only "each file under the adapter's decisions directory". With the one-file form, a later session must decide whether to list the headings the branch adds or changes, the file, or nothing. Smallest rewrite: add a Notes line, or a Scope out-of-scope line, that says what the section lists for the one-file form, for example "a one-file `decisions` lists nothing and says the form is not read (agent's choice)".
- 4 no open call, Scope's first bullet: "`git diff --name-status` between the base and the head" does not say whether the diff starts at the base's tip or at the merge-base. Started at the tip, a branch behind the base lists the base's newer decisions as changes, and the body changes whenever the base moves, which goes against the Notes' D-024 §2 point. It also does not say what a deleted (`D`) entry shows. Smallest rewrite: say the diff is `base...head` (merge-base), as `state.Engine.hasWork` does (`internal/state/state.go:1108`), and that only `A` and `M` entries are listed.
