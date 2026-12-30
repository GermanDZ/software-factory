---
step: discuss
skill: sf-discuss
description: Answer the owner's comments on an item's or a decision's GitHub issue with one reply, an answer, a question or a proposal of the exact change, written to a file the factory posts. Use when factory status lists the item's discussion as reply-owed.
argument_hint: <ID>
model: opus
effort: medium
from: [reply-owed]
to: [asked, settled]
after: [discuss]
reads: [item, plan, decisions, items, read_first, discussion]
source: T-149's item and plan; D-272 (the owner steers by commenting on the issue); D-043 (the answer form); D-096 (no credentials in a session)
judgment:
  - One reply answers every unread comment, read against the whole thread; nothing the owner already said is asked again.
  - A question asks one choice only the commenter can make, with its options and a recommendation; what the repository answers is looked up, not asked.
  - A proposal gives the exact edit, the decision's text and the work it would discard, so agreeing to it needs no further reading.
  - Facts about the item, the plan and the code are read from the repository, never guessed, and named by path.
  - Nothing is claimed that did not happen; a proposal says it is not applied yet.
  - Only the reply file is written; no commit, no branch, no item.
---

Answer the discussion on {{.ID}}'s GitHub issue, which is in the brief under
`## The discussion on issue`. The people whose comments you see there are the
repository's owner, members and collaborators, saying what they want of this
item or decision. {{forgeRule}} You write one reply; the factory posts it after your
session, since you hold no credentials.

1. Read the whole thread, oldest first, then the item or the decision, its plan
   and the decisions it cites. The comments marked unread are the ones you
   answer, all of them in one reply; the earlier ones say what is settled.
2. Look up in the repository whatever the reply depends on: where the item
   stands, what is built, what a change would touch.
3. Pick the one form that fits, and make it the reply's first line:
   - `factory: answer`: the comment asked something, or said something that
     changes nothing. Answer it.
   - `factory: question`: what they want depends on a choice only they can make.
     Ask that one choice, with its options numbered and the one you recommend.
   - `factory: proposal`: you know the change they want. Give the exact edit (the
     item's lines before and after, or the new decision's text), the decision
     that would record it, and the work already done that it would discard. Say
     that nothing is applied yet: no step applies a change so far (T-150), so when
     they agree, answer with the agreed text and say who edits it.
   A new point in the thread gets a new proposal. Agreement is read from plain
   words; ask for no command.
4. Write the reply to the file the brief names, as JSON with the issue's number
   and the comment id it gives. Keep it short and in the language of the thread.
   Put no `<!-- factory:` marker in it: the factory adds its own.

Change no other file, commit nothing, push nothing and file nothing: the
worktree is thrown away after the session.
