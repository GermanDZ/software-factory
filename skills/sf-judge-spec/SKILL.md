---
name: sf-judge-spec
description: Judge whether an item's criteria and scope are good enough to plan or build before a session is spent on it, and write the spec verdict with one line per finding. Use when an item is ready or claimed with no plan and no spec verdict holds for its file.
argument-hint: <ID>
model: opus
effort: medium
---

<!-- Generated from steps/judge-spec.md by `go test ./steps -update`. Edit that file, not this one. -->

The item is $0. The repository's adapter, `.claude/factory.yml`, gives
`<items_dir>` (default docs/work-items), `<base>` (default origin/main), `merge`,
and the `commands` named below. If the `factory` command is installed,
`factory brief $0 --step judge-spec` prints this step with all of them filled
in, plus the item, its plan and the decisions it cites, and what to read first:
the adapter's `read_first` for this step, the item's `reads` and, after the plan,
the plan's `## Read first`. Without `factory`, read those lists yourself.

Judge whether $0, <items_dir>/$0[-<slug>].md, is good enough to plan or build.
You read; you do not rewrite. A fail sends the item to a session that
rewrites it from your findings, so each finding must say what to change.

Claim it first: `factory claim $0`. It makes the branch, the worktree and the
pushed claim, or says which branch already claims it and changes nothing. Work
in the worktree it names. The claim edits the item's `status:`, which changes
the item file's blob, so judge and hash the item only after the claim is
committed and pushed.

Read the item, the items and decisions it cites, `docs/vision.md`'s scope, and
the code the criteria are about. Then check the item against these five points:

1. **Testable from outside.** Each AC-n is one outcome a test can reach from
   outside (a command's output, a file written, a request answered, a record
   persisted), stated from the user's side, never an implementation detail.
   One exception (D-085): a criterion only a person can accept by trying the
   work (feel, visuals, hardware) passes when it is written `AC-n [tried]
   <how to try it>`; a mark on a criterion a test could reach fails.
2. **One session's worth.** The item fits one session, or a plan can split it
   into stages that each fit one.
3. **Scope in and out.** The item says what it covers and what it leaves out.
4. **No open call.** No call a later session would reopen is left unrecorded:
   it is a decision, or drafted in the item's Notes.
5. **Within the vision.** Nothing in the item contradicts `docs/vision.md`'s
   scope.

Write `verdict: pass` when all five hold and `verdict: fail` when any does
not. Write `verdict: owner` only when the item cannot go on without one of the
cases D-005 §3 keeps for the owner (a change to the vision's scope or a success
measure, money beyond the adapter's budgets, an action that cannot be undone or
reaches outside the repository, safety, privacy or legal exposure, or a
question the owner said to ask; `steps/judge-questions.md` holds the list), and
name the case in the finding. With the owner judge running, an `owner` verdict goes to
`sf-judge-owner`, which passes on to a person only D-054 §2's cases.

Then write the verdict, `<items_dir>/$0/judgments/spec.md`.

The `step_hash`, `release`, `model` and `effort` lines below record the rules, the release and the model this verdict was judged by (T-039): write the values given, never ones of your own; the engine routes on none of them.

```markdown
---
judge: spec
verdict: fail
sha: <the output of git hash-object, below>
step_hash: <the step_hash that factory brief $0 --step judge-spec --json prints>
release: <the release that factory brief $0 --step judge-spec --json prints>
model: <the model that factory brief $0 --step judge-spec --json prints>
effort: <the effort that factory brief $0 --step judge-spec --json prints>
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 |
| 2 one session's worth | yes | |

## Findings

- 1 testable from outside, AC-2: <what fails>; <the smallest rewrite>
```

Put the five points in the table, never as bullets: every line of the body that
starts with `- ` or `* ` is read as a finding, and a fail carries them to the
next session as its notes. Set `sha:` to the output of
`git hash-object <items_dir>/$0[-<slug>].md`, run after the claim commit: the
verdict holds for the item as it is, and any later edit to it makes the verdict
stale, so the judge runs again after a rewrite.

Commit only the verdict as `docs($0): spec judged` and push. Don't edit
the item, and change nothing else.

## What good looks like

- Every finding names the rubric point it fails and the AC-n or line it is about, with the smallest rewrite that would fix it.
- No pass for a criterion a test cannot reach from outside, unless only a person can accept it and it is marked `[tried]` with how to try it; nor for one stated as an implementation detail.
- The verdict is owner only for one of D-005 §3's cases, named; every other doubt is a fail finding or passes.
- The sha is the item file's blob after the claim commit, so the verdict holds for the item as it is on its branch.
- Only the claim and the verdict change; the judge never edits the item.
