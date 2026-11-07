# Design

## The problem

Each Claude session should do one task well and leave the repository in a state the next session can pick up with no chat history. Two repositories had grown the same process by hand. One ran it through committed skills; the other described it in prose that each session re-read and re-interpreted. Neither could say, without a person reading branches and PRs, what an item needed next.

## Two things kept apart

1. **The engine is deterministic.** It works out each item's state from the repository and the forge, and it starts sessions. It never judges quality.
2. **Sessions do the judging.** A session runs one skill on one item. Its result counts only when the engine, reading the repository afterwards, sees the state it was meant to reach.

## State is derived, never stored

`factory state <ID>` is a pure function of:

- the item's frontmatter, read from git (the base's version, or the version on the item's own branch), never from a working tree;
- the item's branch (`<type>/<ID>-<slug>`, the id a whole segment), the remote one before a local one unless the local one is ahead;
- `<items_dir>/<ID>/plan.md` on the branch or the base, and its "Owner questions" section;
- whether the branch changes anything beyond the work items;
- which `<ID> AC-n` names the branch's test files hold, AC-1 never counting for AC-10;
- the branch's pull request, open, merged or closed.

Nothing else is recorded, so stopping the engine loses nothing, and a session that works by hand moves the same states.

## The graph

```
            ┌──────── blocked (a dependency isn't done)
            │         unready (no testable criteria)
pending ────┤
            └─▶ ready ─▶ claimed ─▶ planned ─▶ building ─▶ built ─▶ shipped ─▶ done
                  │         └──▶ needs-owner ◀─┘(open owner questions)
                  └─▶ filing (a PR that only files the item)
```

| State | Means | Next |
|---|---|---|
| ready | no branch claims it; dependencies done | `sf-plan` (`sf-build` for kinds that skip the plan) |
| claimed | a branch, no plan, no work | `sf-plan` |
| needs-owner | the plan's owner questions are open | owner |
| planned | plan.md, no work yet | `sf-build` |
| building | work on the branch, some criteria not named by a test | `sf-build` |
| built | every criterion named by a test on the branch | `sf-ship` |
| filing | an open PR that only files or plans the item | merge |
| shipped | an open PR with the work | merge |
| done | status done and no open PR carries it | |

A local branch strictly ahead of its remote counts before the remote: a build that committed but has not pushed has moved the item on. A local branch behind its remote does not.

A merged or closed PR releases its branch: after a filing PR merges, the item is ready; after a stage merges, a planned item is planned again.

## What the engine will not do

Kaze ran two step engines before this one, OpenUP and loom, and retired both (kaze D-036, D-037). What went wrong decides what this one leaves out:

- **No checks of its own.** It reads the repository's own checks and evidence. A rule it seems to need goes into the repository's tests.
- **No fences.** No write-sets, path fences or signed exceptions; the reviewer and the owner's merge rights are the controls.
- **Optional.** Any session can run a skill by hand, and a fix in an outage skips the factory entirely.
- **No completion from bookkeeping.** OpenUP marked work complete when its logs were written (kaze framework defect FD-001). Here, built means tests on the branch name every criterion, and shipped means a PR exists.
- **Nothing vendored.** The process ships as a plugin; a repository holds only its adapter, so no stale copies sit in the tree for agents to read as instructions.

## Steps

Each step is one file in `steps/`, in the shape of OpenUP's task library: the states it starts `from`, the states that mean it worked (`to`), the parts of the brief it `reads`, its model and effort, where its text came from, and 3–8 `judgment` bullets of what good looks like. The body is the instruction, with the repository's commands as `{{cmd "gate"}}`.

The files are the only source. The skills are generated from them, and a test fails when the two drift. `factory brief` renders the same body with the adapter's real commands. The judgment bullets go to the session and the reviewer; the engine never grades them (kaze's loom and OpenUP turned judgment into gates, and both were retired).

## Next

1. `sf-item` and `sf-run` as steps.
2. `factory step <ID>`: run the item's next skill as `claude -p` in its worktree, check the state after, re-prompt up to three times naming what is missing, then mark it stuck.
3. A run log, one line per step, for cycle time, retries and cost.
