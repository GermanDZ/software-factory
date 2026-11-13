---
judge: spec
verdict: fail
sha: 1a53d475ccb9be13ddc9d1a32c3ecffeb14b3fb6
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope "Not changed"; Notes, second draft decision |
| 4 no open call | no | Notes, first and second draft decisions |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, Scope and Notes: the closed, unmerged pull request case is both out and in. "Not changed" lists "how a merged or closed pull request releases its branch", while Scope's "no open pull request" and the second Notes draft decision make a closed pull request with `status: done` on its branch read not done; no AC-n covers it, and today `internal/state/state.go` releases a closed PR's branch and then counts the branch's `done` as Done (`case it.Status == "done" && !open`), so the case is live. Pick one: add "AC-5 With a forge, an item whose branch says `status: done`, whose base does not, and whose only pull request was closed unmerged is listed by `factory status` without `--all`, not as done, with next `sf-ship`", or move the closed case explicitly to "Not changed" and drop the second draft decision.
- 4 no open call, Notes: both draft decisions defer to a plan ("The plan may choose otherwise", "The plan confirms against how `state.go` releases a closed PR's branch"), but the adapter's `skip_plan_kinds: [bug, chore]` means BUG-011 gets no plan; the build goes straight from ready. Rewrite them as the build's calls: state the call as made (with a forge, a branch `done` with no open pull request reads as the pre-ship state, built or verified, next `sf-ship`), say what the build does if a tests verdict no longer covers the head after `factory done`'s commit (for example, it reads built and ship re-runs the judge, or it reads verified because that commit only touches `items_dir`), and state the closed-PR outcome rather than leaving it to be confirmed.
