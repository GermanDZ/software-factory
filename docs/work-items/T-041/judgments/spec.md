---
judge: spec
verdict: fail
sha: c8d6f4a39a13782ea02307570a95c1a141d29993
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3 |
| 2 one session's worth | yes | the Notes' split of ship (AC-5) lets a plan stage it |
| 3 scope in and out | no | Scope, `runner.claude`; `factory adopt` |
| 4 no open call | no | the merge step and ship's merge under `merge: self` |
| 5 within the vision | yes | |

## Findings

- 4 no open call, AC-4 and Scope: the `merge` step (`steps/merge.md:24,28`, run by `factory step`/`run` for `judged`, `filing` and `shipped` items, `internal/state/state.go:59-68`) and ship's step 7 (`{{merge}}`, `steps/ship.md:94,105`) run `gh pr view` and `gh pr merge` in the session under `merge: self`. With `gh` denied (AC-1), nothing in the item says who merges, so AC-4 would strip the merge from those briefs and leave nobody to do it. The smallest rewrite: add a criterion such as "AC-6 Under `merge: self`, `factory step <D-NNN>` on a judged decision, and ship on an item whose gate is green, merge the pull request through a runner after tool, not the session. A fake session that holds no credentials leaves the pull request merged on a fake forge, and the run log lists the merge as a tool run." Add one Scope line naming a `merge` tool (D-007 §3's forge interface already has merge). Or, if the merge stays in the session, say so in Scope, list `gh pr merge` as the one allowed forge call, and record that as a draft decision in Notes.
- 3 scope in and out, Scope's first bullet: `runner.claude` (`internal/runner/runner.go:1036`) also starts the sessions of `factory adopt` (`adopt.go:100`), `factory inception` (`runner.go:852`), `factory file` (`runner.go:959`) and `factory retro` (`retro.go:71`). The item covers inception only as an owner question and doesn't name adopt at all. Adopt's session pushes a branch and opens a pull request in another repository (physical view, trust boundaries, D-082). The smallest rewrite: in Scope, say whether `factory adopt`'s session loses its credentials, with the runner pushing and opening its pull request as an after tool, or is left out as a named exception that the physical view keeps. Do the same for `factory file` and `factory retro`, since AC-3 counts on their pushes, though the title says only `factory step` and `factory run`.
- 1 testable from outside, AC-3: it bundles four outcomes. These are the push after the session for five branch kinds, the opening of the pull request with `forge: github`, the run log's tool runs, and the failed push's `error`. One test failing would not say which one broke. The smallest rewrite: split it into "AC-3 after the session, the origin holds the session's commits on its branch (filing, plan, build, a judge's verdict branch, retrospective)", "AC-3b with `forge: github`, the filing's, the owner judge's and the retrospective's pull request is opened by the runner", and "AC-3c the run log lists the push and pull request as tool runs; a failed push is named in `error` and the outcome is what the state reads".
