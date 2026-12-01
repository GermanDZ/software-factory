---
judge: owner
verdict: answered
sha: 5783f87467aba5b9e9014beea80a4386846c9b86
step_hash: 3f75cd996084
release: v0.2.1-0.20261130195052-2fda2f79fb7a
model: opus
effort: high
---

## Reasons

- The spec judge kept the item for the owner on its Notes' "Owner question" (deleting origin branches, cited as D-005 §3 case 3). D-054 §2 supersedes D-005 §3 for all but its five cases, so the call is the owner judge's unless one of them holds. None does: the sweep deletes an origin branch only when the item reads `done` on the base and the branch's tip is an ancestor of the base, so no commit is lost and the ref can be pushed again from the base (not case 2, deleting data); the origin is the repository's own remote, which every step already pushes to and, under `merge: self` (D-054 §6, D-071), merges into (not case 3, sending anything outside the repository); nothing is deployed or paid, and no safety, privacy or legal exposure arises. Answer: yes, on the item's three conditions, the third being the opt-in `sweep:` in the adapter. The question moved to Notes as "Answer taken", with the draft decision the build writes; AC-1 keeps `origin branch`.
- Finding 1 (AC-3's `--max`): AC-3 now says `factory run --max 3` in a fixture where two steps are taken and then no item needs a session leaves three lines, which matches `Run`'s `for steps < max` loop the judge cited; the `--max 2` nothing-ready case stays at one line.
- Finding 3 (origin filing branches): taken in scope, agent's choice, with a draft decision in Notes. Changes, AC-1 (`origin filing branch` on the `swept` line, five parts) and AC-5 (`git ls-remote origin` no longer lists `docs/<ID>-file`, naming `docs/BUG-024-file` and `docs/T-085-file`) now say so; the same ancestor check means nothing is lost, so the answer to the owner question covers it.
- Finding 4 (a partly kept item): the rule is "swept whole or kept whole", drafted in Notes with its reason (a worktree with an uncommitted change holds its branch, so a partial sweep would leave a half-swept item). Scope's Changes and AC-2 now say the sweep removes none of the item's parts, prints one `kept T-1: <reason>` line naming the first reason (worktree, then branches), and no `swept` line. AC-1 adds that a `swept` line names only the parts it removed when some are already gone, so the second-sweep-prints-nothing clause of AC-2 holds.
- Added a draft decision in Notes for a git command that fails after the checks pass (a `kept` line, next item, exit 1, handled by AC-4), so the build has no open call there.
- No question is left that one of D-054 §2's five cases holds, so the verdict is `answered`; the item goes back to `sf-judge-spec`. Only the item file and this verdict changed.

## Read

- the brief (its copies of CLAUDE.md, docs/process.md §3, the item, D-008, D-007, D-018)
- `CLAUDE.md`
- `docs/work-items/T-088.md`
- `docs/work-items/T-088/judgments/spec.md`
- `docs/decisions/D-054.md` (points 1 and 2, cited by the brief for what reaches a person)
