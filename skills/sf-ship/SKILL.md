---
name: sf-ship
description: Gate a built branch and open its pull request (merge the base, independent acceptance review, the full local gate, a PR with an AC evidence table). Use when every criterion of the item's stage is named by a test, or the owner asks to ship.
argument-hint: <ID>
model: sonnet
effort: medium
---

<!-- Generated from steps/ship.md by `go test ./steps -update`. Edit that file, not this one. -->

The item is $0. The repository's adapter, `.claude/factory.yml`, gives
`<items_dir>` (default docs/work-items), `<base>` (default origin/main), `merge`,
and the `commands` named below. If the `factory` command is installed,
`factory brief $0 --step ship` prints this step with all of them filled
in, plus the item, its plan and the decisions it cites.

Ship $0's branch, from its worktree.

1. Merge the base: `git fetch origin && git merge <base>`. Regenerate
   generated files rather than hand-merging them.
2. Review the branch. After the merge, run `factory state $0`.
   If it reads `verified`, the tests judge's verdict holds for this head:
   read `<items_dir>/$0/judgments/tests.md`, carry its findings into the
   pull request, and don't start the sf-ac-reviewer agent.
   Otherwise (the merge brought changes, or no judge ran),
   start the sf-ac-reviewer agent with the item id.
   Either way, run `/code-review`. Fix what they find, or list what you left
   and why.
3. Run the adapter's `gate` command and read the summary. If anything fails, fix it or stop
   and show the failure. Never open the pull request red.
4. If the item is finished, set `status: done` in its work item.
5. Push the branch and open the pull request, from the repository's template if
   it has one, with:
   - a table of every AC-n: the test that names it (file:line) and its result;
   - the test plan: the commands you ran and their result lines;
   - where the gate ran: the command and the sha it ran at;
   - Not checked: the checks that didn't run, as plain bullets, or "None";
   - one "Gotchas" line if something here would trip the next session.
6. If the adapter says `merge: self` and the gate is green, merge the pull request; otherwise don't merge, and give the owner its URL. (With `forge: none` there is no pull request: run `factory brief $0` for the local steps.) If Claude Code's permission check refuses the merge, don't retry
   it another way: say the pull request is ready and give its URL.

## What good looks like

- The branch holds the latest base, and the gate ran after that merge, at the sha being shipped.
- Every AC-n in the table points at a test, by file:line, that ran green at that sha.
- The reviewer ran only when no current tests verdict covered the head; a current verdict's findings are in the pull request.
- The reviewer's findings are fixed, or listed with the reason they were left; none is dropped.
- The pull request says what it did not check.
- The item's status tells the truth: done only when every criterion is met.
