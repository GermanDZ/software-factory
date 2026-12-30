---
tests: [cmd/factory/sessiontest/discuss_acceptance_test.go]
---

Every test runs the built binary, online, on a clone whose adapter has `forge: github` and `discussions: true`. The fake `gh` keeps issues and comments on disk, answers the plan's GraphQL listing one document per issue, and stores what is posted. The fake `claude` writes the plan's `discuss.json` and logs each session's step, id and prompt. Rows are read from `status --all --json` by their `next` and `issue`.

- AC-1: `TestAcceptanceT149Rows`, two subtests "T-149 AC-1: …".
  - The rows with next `sf-discuss` are exactly those of: an item, a done item asked again after an answer, a comment that quotes the form below its first line, and a proposed decision linked by a marker in a comment that also asks. Each has its issue's number, and the item's or decision's own row stays beside it.
  - No row for: an `answer` or `applied` last, no comment, a closed issue, or the factory's own marker comment, alone or after an answer.
  - With the key absent, `false`, or `forge: none`, and with the comment answered: no row, `step --step discuss` exits non-zero, and neither it nor `run` starts a discussion. Offline or on a failed listing, `status` exits 0 and says once that discussions were not read.
- AC-2: `TestAcceptanceT149Reply`, subtests "T-149 AC-2: …".
  - `step T-1 --step discuss` runs one session. Its brief holds the item, the plan, the cited decision, the issue and both trusted comments, and not another issue's thread. The reply is on that issue once.
  - It stays once after `factory discuss` again with no file and with the file put back, after the step again, and after a session that answers an already answered comment.
  - The same for a decision's row.
  - A comment that arrives during the session is still owed after the reply, and the next round reads it.
  - Five refused replies: no form, the form on a later line, `applied` (the plan's call 4), another item's issue, an unlinked issue. Nothing is posted, the step fails and says so, and the reply stays owed.
- AC-3: `TestAcceptanceT149Strangers`, one subtest "T-149 AC-3: …". `NONE`, `CONTRIBUTOR` and `FIRST_TIME_CONTRIBUTOR` comments owe nothing and start no session; a member's and a collaborator's do. A stranger's `factory: answer`, or 110 comments after the owner's, hides nothing; a stranger's marker links nothing. No brief holds a stranger's words, a stranger's issue text included.
- AC-4: `TestAcceptanceT149Hold`, four subtests "T-149 AC-4: …".
  - After a question on a ready item, and a proposal on one in flight, both three days old: the row's next is `person`, with `waiting: 3d` and the reply's time in `waiting_since`. `run` starts nothing on T-1, also after a stranger's comment, and goes on to T-2. T-2 has a `[tried]` criterion under `person_queue: 1`, so the open question must not count (call 6). `factory step T-1` by hand runs the item's own step.
  - A collaborator's comment makes the reply owed, and the run answers and then does T-1's own step. Closing the issue removes the row and lets the run start T-1.
- AC-5: no test. It is marked `[tried]`: a person comments on a real item's issue after the merge.
- AC-6: `TestAcceptanceT149RunAnswersFirst`, subtests "T-149 AC-6: …".
  - An item's and a decision's replies are the run's first two sessions, before the item in flight, the ready one and an issue the inbox would file; the rest follow in order.
  - A discussion that writes no reply runs once, its item's own step does not start (call 7), and the other items run.
  - A paused run starts nothing, and after the resume the reply is first. After `--budget`, or the adapter's `daily_usd`, is spent by one reply, the second does not start.
  - With `person_queue: 1` full, the reply still runs first and the item's own start stays held.

On the base every subtest fails by assertion: no row reads `sf-discuss` and there is no step `discuss`. The fake `gh` and the fake session were also run by hand, and their JSON parsed. No implementation has passed these tests yet.
