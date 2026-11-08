---
step: ship
skill: sf-ship
description: Gate a built branch and open its pull request (merge the base, independent acceptance review, the full local gate, a PR with an AC evidence table). Use when every criterion of the item's stage is named by a test, or the owner asks to ship.
argument_hint: <ID>
model: sonnet
effort: medium
from: [built, verified]
to: [shipped, done]
reads: [item, plan, read_first, missing]
source: kaze-webapp .claude/skills/sf-ship (2026-11-07); OpenUP Integrate and Create Build (practice-technical/continuous_integration)
judgment:
  - The branch holds the latest base, and the gate ran after that merge, at the sha being shipped.
  - Every AC-n in the table points at a test, by file:line, that ran green at that sha.
  - The reviewer ran only when no current tests verdict covered the head; a current verdict's findings are in the pull request.
  - The reviewer's findings are fixed, or listed with the reason they were left; none is dropped.
  - The pull request says what it did not check.
  - "The item's status tells the truth: done only when every criterion is met."
---

Ship {{.ID}}'s branch, from its worktree.

1. Merge the base: `git fetch origin && git merge {{.Base}}`. Regenerate
   generated files rather than hand-merging them.
2. Review the branch. After the merge, run `factory state {{.ID}}`.
   If it reads `verified`, the tests judge's verdict holds for this head:
   read `{{.Items}}/{{.ID}}/judgments/tests.md`, carry its findings into the
   pull request, and don't start the sf-ac-reviewer agent.
   Otherwise (the merge brought changes, or no judge ran),
   start the sf-ac-reviewer agent with the item id.
   Either way, run `/code-review`. Fix what they find, or list what you left
   and why.
3. Run {{cmd "gate"}} and read the summary. If anything fails, fix it or stop
   and show the failure. Never open the pull request red.
4. If the item is finished, set `status: done` in its work item.
{{if eq .Forge "none"}}5. The repository has no forge, so the evidence a pull request would carry goes
   in {{.Items}}/{{.ID}}/shipped.md, committed on the branch:
   - a table of every AC-n: the test that names it (file:line) and its result;
   - the test plan: the commands you ran and their result lines;
   - where the gate ran: the command and the sha it ran at;
   - Not checked: the checks that didn't run, as plain bullets, or "None";
   - one "Gotchas" line if something here would trip the next session.
6. Push the branch. {{merge}}{{else}}5. Push the branch and open the pull request, from the repository's template if
   it has one, with:
   - a table of every AC-n: the test that names it (file:line) and its result;
   - the test plan: the commands you ran and their result lines;
   - where the gate ran: the command and the sha it ran at;
   - Not checked: the checks that didn't run, as plain bullets, or "None";
   - one "Gotchas" line if something here would trip the next session.
6. {{merge}} If Claude Code's permission check refuses the merge, don't retry
   it another way: say the pull request is ready and give its URL.{{end}}
