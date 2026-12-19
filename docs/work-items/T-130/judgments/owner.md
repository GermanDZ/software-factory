---
judge: owner
verdict: answered
sha: 4aae73c34f01feaf8956d505abad617b5aba367e
step_hash: b6c06acd4a4f
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: high
---

## Reasons

- The spec judge kept one question (`docs/work-items/T-130/judgments/spec.md`, Findings): may a trial of Claude Ship run, and where. Running one installs the Claude GitHub App on a repository and needs a Team or Enterprise plan, so a yes would be sending outside the repository and paying (D-054 §2, cases 3 and 4). A no reaches neither case, so the call is the agent's.
- Answer taken (agent's choice): no trial. The item is priority low and its Scope asks for a read, a differential row and a proposed decision, all of which the published sources can carry. A trial adds evidence but needs a person for the install and the plan, and would hold a low-priority read behind them. The read can say what it rests on, and a trial can amend it later.
- Rewrote `docs/work-items/T-130.md` as the spec judge's finding said to do on a decline: the title now reads "from its published sources alone", and Scope says the read is from the two URLs in Notes and states that in its first lines, with any trial (installing the App, buying a plan) out of scope.
- Moved the Notes "Owner question" to an "Answer taken" line with its reasons and a draft decision for the build to write: the read is from published sources; a trial, if wanted, is its own item held for a person under D-054 §2 cases 3 and 4, in the shape the item first recommended (a scratch repository, three replayed pull requests, observe mode).
- Fetching the two public URLs to write the read sends nothing outside the repository, so no case of D-054 §2 is left in the item; the spec judge reads it again.

## Read

- `CLAUDE.md`
- `docs/process.md#3-branches-worktrees-and-commits` (in the brief)
- `docs/work-items/T-130.md`
- `docs/work-items/T-130/judgments/spec.md` (the brief says it names which judge kept the item)
- `docs/reviews/2026-12-09.md:170-185` (cited by the spec judge's finding)
- D-005 (in the brief)
