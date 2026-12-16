---
step: judge-owner
skill: sf-judge-owner
description: Decide in the owner's place on one proposed decision, accepting it or superseding it with a new one, or answer the questions a judge kept for the owner, and pass to a person only the irreversible and outside-the-repository cases of D-054 §2; write the owner verdict. Use when a decision reads proposed or an item reads needs-owner.
argument_hint: <D-NNN or ID>
model: opus
effort: high
judges: plan
from: [proposed, needs-owner, built, verified, shipped]
after: [push, open-pr]
to: [judged, needs-person, planned, claimed, ready, building, built, verified, shipped, commented, conflicted, unready, refuted, parked, blocked]
reads: [item, plan, decisions, items, read_first, rounds]
source: D-054 §1, §2 (the owner judge and what still reaches a person); D-055 (its verdicts and the decision rows); D-005 §4 (accept or supersede)
judgment:
  - Every verdict gives its reasons, citing the decision's lines and the files read, and lists every file it read.
  - The verdict is person exactly when the call is one of D-054 §2's cases, named; never for scope, success measures or money, which are the judge's.
  - A supersede names what the new decision changes and why the old call does not stand; the new one reads accepted with the owner-judge line, the old one superseded.
  - An accept changes only the decision's status and Accepted by lines; nothing outside the decisions directory changes, and for an item nothing outside its plan, item file and verdicts, but a split's new items, each on its own filing branch.
  - The sha is the decision's blob before any edit (on the base; after the last edit on an item's branch), or for an item the subject's blob after the last edit.
  - The judge reads only what this brief names, opening another file only when a citation calls for it, and says so in the verdict.
  - A person verdict carries Doing, Options, Recommendation and Blocked beside Reasons, the pick and the main block each on its first line, so the person can answer without opening another file.
---

Decide for {{.ID}} in the owner's place (D-054 §1): a proposed decision in
{{.Decisions}}/ that every later session reads to know whether it still
stands, or an item a judge kept for the owner (`needs-owner`). Read what the
brief names; nothing else unless a citation calls for it.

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
A criterion marked `AC-n [tried]`, which a person accepts by trying the
merged work, is none of these cases and never makes `person`: the try waits
in the person's queue after the merge, not before it (D-085).

**What a `person` verdict asks** (T-091). A `person` verdict, a decision's
or an item's, is a ticket the person answers without opening another file.
Beside `## Reasons` it carries four sections: `## Doing`, what the work was
doing when it stopped, in a line or two; `## Options`, the answers open to
the person, one line each as `- ` lines; `## Recommendation`, the option you
would pick and why, the pick on its first line; and `## Blocked`, what stays
blocked until a person answers, the main thing on its first line.
`factory status` shows the first line of Recommendation and of Blocked on
the row; the dashboard shows all four. The engine never requires them: a
verdict without them reads as before.

## A decision

Work in the worktree the runner gives you, or your own, on a branch
`docs/{{.ID}}-judge` from {{.Base}} (`git switch -c docs/{{.ID}}-judge`). That
exact name is the one the engine reads. If `origin/docs/{{.ID}}-judge` already exists
(under `merge: self`, a judged branch that no longer merges into {{.Base}}
reads `proposed` again), switch to it instead, merge {{.Base}}, resolve, and
judge again on the new tip: take the blob from {{.Base}}
(`git rev-parse {{.Base}}:{{.Decisions}}/{{.ID}}.md`). Before you edit anything, take the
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

Write `{{.Decisions}}/judgments/{{.ID}}.md`.

The `step_hash`, `release`, `model` and `effort` lines below record the rules, the release and the model this verdict was judged by (T-039): write the values given, never ones of your own; the engine routes on none of them.

Doing, Options, Recommendation and Blocked go only in a `person` verdict.

```
---
judge: owner
verdict: accept | supersede | person
sha: <the blob you took before any edit>
step_hash: {{.StepHash}}
release: {{.Release}}
model: {{.Model}}
effort: {{.Effort}}
---

## Reasons

- one line per reason, citing the decision's lines and the files

## Doing

what the work was doing when it stopped

## Options

- one line each

## Recommendation

the option you would pick, then why

## Blocked

what stays blocked until a person answers

## Read

- every file you read
```

Commit as `docs({{.ID}}): owner judged` on `docs/{{.ID}}-judge`{{if .Runner}}; the runner pushes the branch
and opens its pull request after the session (you hold no credentials to push){{else}}, and push with
`git push -u origin docs/{{.ID}}-judge`. With `forge: github`, open its pull
request (`gh pr create --fill`){{end}}; the merge is the owner's under
`merge: owner`; under `merge: self`, sf-merge merges it. Then `factory state {{.ID}}` reads `judged` (or
`needs-person`).

## An item

The questions judge kept owner questions in {{.Items}}/{{.ID}}/plan.md, or
the spec judge kept the item itself ({{.Items}}/{{.ID}}/judgments/spec.md says
which). Work on the item's branch, in its worktree.

- Answer every question outside the five cases as the agent's choice, with
  its reasons: move it from `## Owner questions` to `## Answers taken` with a
  drafted proposed decision, and leave `## Owner questions` as `None.` when
  none is left. For a spec `owner`, rewrite the item's scope or criteria so
  the question no longer stands, and the spec judge will read it again.
- Keep only a question one of the five cases holds, naming the case.

Write {{.Items}}/{{.ID}}/judgments/owner.md with `judge: owner`,
`step_hash: {{.StepHash}}`, `release: {{.Release}}`, `model: {{.Model}}` and
`effort: {{.Effort}}` with the values given (T-039), `verdict: answered` (or `person` when you kept one), the reasons and the files
you read, and `sha` the blob, **after your last edit**, of the file whose
questions you answered: `git hash-object {{.Items}}/{{.ID}}/plan.md` for the
questions judge's, `git hash-object {{.Items}}/{{.ID}}.md` for the spec
judge's. Commit as `docs({{.ID}}): owner judged`{{if .Runner}}; the runner pushes the branch after the session (you hold no credentials to push).{{else}} and push.{{end}} Then
`factory state {{.ID}}` reads `planned` (or `claimed` or `ready`, next
`sf-judge-spec`), or `needs-person`.

The verdict, for this case and for the two below; Doing, Options,
Recommendation and Blocked go only in a `person` verdict:

```
---
judge: owner
verdict: answered | person
sha: <the blob after your last edit>
step_hash: {{.StepHash}}
release: {{.Release}}
model: {{.Model}}
effort: {{.Effort}}
---

## Reasons

- one line per reason, citing the files

## Doing

what the work was doing when it stopped

## Options

- one line each

## Recommendation

the option you would pick, then why

## Blocked

what stays blocked until a person answers

## Read

- every file you read
```

### An item a judge failed `judge_rounds` times

When a note reads "the spec judge failed it in <n> rounds" or "the tests
judge failed it in <n> rounds", no question is open: the judge failed the
item (or the branch) at that many subjects in a row, and each fix did not
satisfy it (T-055). The notes name each round's subject and commit and carry
the last round's findings; the brief's "The rounds" part carries every
round's findings under its round and the sha its verdict judged. Read what was tried before deciding.

- For the spec judge's loop, rewrite the item's criteria or scope so the
  findings no longer stand, keeping its owner questions and draft decisions
  in its Notes.
- For the tests judge's loop, choose one of four, and say in the verdict's
  reasons which and why. Change nothing outside {{.Items}} on the item's
  branch: a file there, a decision included, makes the tests verdict stale
  and sends the item back to the tests judge instead of the build.
  1. **Build again with notes**, when the findings are about the code and
     the plan's reading of the criteria stands: draft the call the build
     should follow (what the criterion means, or how a test can reach it)
     under the plan's `## For the build session`, as a draft decision the
     build writes. The item reads `refuted`, next `sf-build`.
  2. **Re-plan**, when the same criterion failed in every round, so the
     plan's reading of it is wrong: rewrite the plan's stages and facts for
     that criterion. Keep `judgments/tests.md`: the code did not change, so
     the build answers its findings against the new plan and deletes it in
     its fix. The item reads `refuted`, next `sf-build`.
  3. **Split**, when the rounds failed different criteria each time, or the
     findings name criteria of different outcomes that no one plan stage
     holds: narrow the item's `acceptance` to a first slice its built code
     already meets and its tests already name, keep `status: in-progress`,
     and delete {{.Items}}/{{.ID}}/judgments/tests.md in the same commit (the
     old findings may be about criteria the split moved out). File each later
     slice as a new item, as `factory file` does: {{if .Runner}}under the
     runner, by `sf-item`'s steps in this session (a nested `factory file`
     cannot push here): take its id with {{tool "next-id" "T"}}, make a
     worktree of its own outside the item's, write the item with
     {{tool "new" "item" "<NEW>"}}, commit it on `docs/<NEW>-file`, and remove
     the worktree; the runner pushes the branch and opens its pull request
     after the session{{else}}`factory file "<the slice>"`, which files it on
     its own `docs/<NEW>-file` branch{{end}}. Name the new ids, and what moved
     to each, in the original's Notes, with the tests that still name a moved
     criterion by the original's id: they stay until the new item's build
     renames them. The item reads `built`, next
     `sf-judge-tests`, which judges the narrowed criteria afresh.
  4. **Park**, when the item's Why no longer holds or another item now
     covers it: set `status: parked` in the item file on its branch; the
     branch and its verdicts stay as the record. The item reads `parked`,
     which `factory next` and `factory run` never offer. D-054 §2's cases
     are not a park: they are `person`, below.
- Keep it for a person only for one of the five cases, naming the case.

Write {{.Items}}/{{.ID}}/judgments/owner.md with `judge: owner`,
`step_hash: {{.StepHash}}`, `release: {{.Release}}`, `model: {{.Model}}` and
`effort: {{.Effort}}` with the values given (T-039), `verdict: answered` (or `person`), the reasons and the files you read, and
`sha` `git hash-object {{.Items}}/{{.ID}}.md` after your last edit (the spec
loop) or the commit the last failed tests verdict names (the tests loop).
The engine counts the rounds again from your verdict's commit, so the item
gets the full number of rounds before it comes back. Commit as
`docs({{.ID}}): owner judged`{{if .Runner}}; the runner pushes the branch after the session (you hold no credentials to push).{{else}} and push.{{end}} Then `factory state {{.ID}}` reads
`unready` (next `sf-revise-item`), `ready` or `claimed` (next
`sf-judge-spec`, when you rewrote the item), `refuted` (next `sf-build`, a
build again or a re-plan), `built` (next `sf-judge-tests`, a split),
`parked` (a park), or `needs-person`.

### An item the build stopped on `judge_rounds` times

When a note reads "the build stopped on it <n> times with its criteria
unchanged", no judge failed it: a build found the item does not match the
code, wrote `stop.md`, and each revise between the stops left the item's
`acceptance` list as it was, so the next build found the same thing (T-076,
D-138). The notes name each stop's item sha and commit and carry the last
stop's findings; the brief's "The rounds" part carries every stop's findings
under its stop. Read the findings and the revises' Notes before deciding.

Choose one of six, and say in the verdict's reasons which and why. Change
nothing outside {{.Items}}, and leave `stop.md` in place: every option but
the person edits the item file, which makes the stop stale.

1. **Build again with a call**, when the criteria stand and the build
   misread them: write the call the build follows (what the criterion
   means, which code it uses) under the plan's `## For the build session`,
   as a draft decision the build writes, and a line in the item's Notes
   naming it; an item with no plan (a kind that skips it) takes the call in
   its Notes alone: don't create a plan for it. The item reads what it read
   before the stops, next `sf-build`.
2. **Rewrite the criteria**, when the findings stand: edit the `acceptance`
   lines they name so the criteria match the code, answering each finding
   in the item's Notes. The count starts again at the next stop, since the
   list changed. Next `sf-build`.
3. **Re-plan**, when the criteria stand but the plan's reading of the code
   is what the build stopped on: rewrite the plan's stages and facts, with a
   line in the item's Notes so the stop goes stale. Next `sf-build`.
4. **Split**, when the findings hold for some criteria and not others:
   narrow the item's `acceptance` to the slice the code can meet and file
   the rest as new items, as the tests loop's split above does. Next
   `sf-build`.
5. **Park**, when the item's Why no longer holds or another item covers it:
   set `status: parked` in the item file on its branch. The item reads
   `parked`.
6. **Pass it to a person**, `verdict: person`, when only a person can
   answer: one of D-054 §2's cases, named, or a criterion that needs an
   artifact only a person can produce (a run longer than a session's
   command can hold, T-051's case). Where a person accepts the criterion by
   trying the work, rewrite it as `AC-n [tried] <how to try it>` (D-085)
   instead, which is option 2.

Write {{.Items}}/{{.ID}}/judgments/owner.md as above (its template, with the four sections of a `person`), `verdict: answered`
(or `person`), with `sha` `git hash-object {{.Items}}/{{.ID}}.md` after your
last edit. The engine counts the stops again from your verdict's commit, so
the build gets the full number of stops before the item comes back. Commit
as `docs({{.ID}}): owner judged`{{if .Runner}}; the runner pushes the branch after the session (you hold no credentials to push).{{else}} and push.{{end}} Then `factory state {{.ID}}`
reads `planned`, `building`, `refuted`, `built`, `commented` or
`conflicted` (next `sf-build`, or `sf-judge-tests` for `built`), `claimed`
or `ready` (next `sf-judge-spec`, on an item with no plan or work, whose
spec verdict your edit made stale), `parked`, or `needs-person`; with no edit to the item file the stop is still current
and it reads `unready`, next `sf-revise-item`, its count restarted.

## A decision on an item's branch

Under `merge: self`, a decision the item's branch adds is judged on that
branch before the pull request merges (D-071 §3): the brief's "Branch
decisions" part names each one owed, with its blob at the branch. Work on the
item's branch, in its worktree, and judge every owed decision in this one
session.

Decide each as for a decision above (accept, supersede or person), then write
`{{.Decisions}}/judgments/D-NNN.md` on the item's branch with `sha` the
decision's blob **after your last edit**: `git hash-object {{.Decisions}}/D-NNN.md`
once its status reads `accepted` (for a supersede, the old decision's blob
after setting it `superseded`; for person, its blob as it is). Unlike a
decision on the base, a pin taken before the edit is stale the moment you
accept. Commit as `docs({{.ID}}): owner judged D-NNN` on the item's
branch{{if .Runner}}; the runner pushes the branch after the session (you hold no credentials to push){{else}}, and push it{{end}}. Then `factory state {{.ID}}` reads the state it had (`built`,
`verified` or `shipped`) with a next other than sf-judge-owner, or
`needs-person`.
