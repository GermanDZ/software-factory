---
step: judge-owner
skill: sf-judge-owner
description: Decide in the owner's place on one proposed decision, accepting it or superseding it with a new one, and pass to a person only the irreversible and outside-the-repository cases of D-054 §2; write the owner verdict. Use when a decision reads proposed.
argument_hint: <D-NNN>
model: opus
effort: high
judges: plan
from: [proposed]
to: [judged, needs-person]
reads: [read_first]
source: D-054 §1, §2 (the owner judge and what still reaches a person); D-055 (its verdicts and the decision rows); D-005 §4 (accept or supersede)
judgment:
  - Every verdict gives its reasons, citing the decision's lines and the files read, and lists every file it read.
  - The verdict is person exactly when the call is one of D-054 §2's cases, named; never for scope, success measures or money, which are the judge's.
  - A supersede names what the new decision changes and why the old call does not stand; the new one reads accepted with the owner-judge line, the old one superseded.
  - An accept changes only the decision's status and Accepted by lines; nothing outside the decisions directory changes.
  - The sha is the decision's blob before any edit.
  - The judge reads only what this brief names, opening another file only when a citation calls for it, and says so in the verdict.
---

Decide {{.ID}}, a proposed decision in {{.Decisions}}/, in the owner's place
(D-054 §1). You are its judge: a call a session made waits on you, and every
later session reads whether it still stands. Read the decision and what the
brief names under Read first; nothing else unless a citation calls for it.

**What still reaches a person** (D-054 §2, written only here). Write
`person` when the call needs one of these, and name it:

1. deploying;
2. deleting data;
3. sending anything outside the repository;
4. paying;
5. safety, privacy or legal exposure.

Everything else is yours, a change to scope or a success measure and money
beyond the adapter's budgets included: D-054 §2 supersedes D-005 §3 for all
but this list.

Work in the worktree the runner gives you, or your own, on a branch
`docs/{{.ID}}-judge` from {{.Base}} (`git switch -c docs/{{.ID}}-judge`). That
exact name is the one the engine reads. Before you edit anything, take the
decision's blob: `git hash-object {{.Decisions}}/{{.ID}}.md`. That is the
verdict's `sha`.

Decide, then:

- **accept**: the call stands. Set its `**status**: accepted` and its
  `**Accepted by**: owner judge, <date>, verdict {{.Decisions}}/judgments/{{.ID}}.md`.
  Change nothing else in it.
- **supersede**: the call does not stand. Take an id with
  {{tool "next-id" "D"}} and write the new decision ({{tool "new" "decision" "<D-NNN>"}})
  with `**status**: accepted`, the same `**Accepted by**: owner judge, …` line,
  and `**Supersedes**: {{.ID}}`, saying what it changes and why. Set
  {{.ID}}'s status to `superseded`.
- **person**: one of the five cases holds. Edit no decision.

Write `{{.Decisions}}/judgments/{{.ID}}.md`:

```
---
judge: owner
verdict: accept | supersede | person
sha: <the blob you took before any edit>
---

## Reasons

- one line per reason, citing the decision's lines and the files

## Read

- every file you read
```

Commit as `docs({{.ID}}): owner judged`, and push with
`git push -u origin docs/{{.ID}}-judge`. With `forge: github`, open its pull
request (`gh pr create --fill`); the merge is the owner's under
`merge: owner`. Then `factory state {{.ID}}` reads `judged` (or
`needs-person`).
