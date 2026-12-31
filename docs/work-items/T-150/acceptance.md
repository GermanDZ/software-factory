---
tests: [cmd/factory/sessiontest/apply_acceptance_test.go]
---

Every test runs the built binary, online, on a clone of a bare origin, with T-149's fake forge and session (`discuss_acceptance_test.go`) extended here: the fake `gh` keeps pull requests over the origin's own branches and really merges there, and the fake session edits its worktree before it writes `discuss.json`, with the plan's `decision` field. Results are read from the origin's refs and files, the posted comments and `status --all --json`.

- AC-1: `TestAcceptanceT150Unclaimed`, five subtests "T-150 AC-1: …".
  - After an agreement, and after a first clear instruction: one open pull request against main whose only change is the item's file, one `factory: applied` comment with its URL, the item still `ready`; the step and the tool again add nothing.
  - `merge: self`: not merged with a red or a running check, and the item's own step does not start; merged by `factory run` once green, then planned from a brief that holds the agreed criterion. `merge: owner`: open whatever the checks, by `run` or `merge`.
  - An edit that also writes a verdict, another item or a decision file is not applied (the plan's "What differs", 2).
- AC-2: `TestAcceptanceT150Claimed`, twelve subtests "T-150 AC-2: …".
  - No work, the plan on the branch, the base or both: one commit on the pushed branch, the comment names it, no pull request, the clone's own branch follows, next `sf-plan`; a new plan is in force again. Under a spec judge, next `sf-judge-spec` (the plan's call 5).
  - Work and a passing verdict, with and without a pull request open: a changed criterion, or a change to the text alone (call 7), reads `building`, next `sf-build`; neither `merge` nor `run` merges it. After a build that deletes `agreed.md`, next `sf-judge-tests`.
  - A criterion a test names is not reworded under its number (call 8). A priority alone sends nothing back.
  - With a live session's line in the run log, neither the step nor `factory discuss` commits; once it ended the change is applied. A shipped item is not merged while a reply is owed or a proposal waits (call 10), and is once settled.
- AC-3: `TestAcceptanceT150Done`, four subtests "T-150 AC-3: …". The pull request adds only `T-3.md`, pending, on the same issue, naming T-1; after `factory merge T-1` the done file's blob is the same and T-3 reads `ready`. An edit of the done item, alone or beside a new one, and a new item that does not name it, are not applied.
- AC-4: `TestAcceptanceT150Decision`, five subtests "T-150 AC-4: …". On a proposed and on an accepted decision: a new accepted one with the commenter's login, the comment's date and link, the old one `superseded` and otherwise unchanged, no row for either once merged. An applied reply with no decision is refused. On an unclaimed and a claimed item, the decision is in the item's one commit, supersedes nothing and owes no judge.
- AC-5: `TestAcceptanceT150Outside`, seven subtests "T-150 AC-5: …": a tracked, untracked, session-committed or deleted file, a link, a directory whose name only starts like the items directory, and a claimed item. The origin's refs are unchanged, there is no pull request, one comment says "not applied" and names the path, and a later `run` changes nothing.

On the base every subtest fails by assertion: `applied` is refused, so there is no pull request, commit or comment, and `factory merge` merges a shipped item whose reply is owed. The fake `gh`'s create, view, list and merge, and the fake session's reply file, were also run by hand. No implementation has passed these tests yet, so what each checks after its first failure has not run.
