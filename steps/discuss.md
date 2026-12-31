---
step: discuss
skill: sf-discuss
description: Answer the owner's comments on an item's or a decision's GitHub issue with one reply, an answer, a question, a proposal of the exact change or the change itself once agreed, written to files the factory posts and commits. Use when factory status lists the item's discussion as reply-owed.
argument_hint: <ID>
model: opus
effort: medium
from: [reply-owed]
to: [asked, settled]
after: [discuss]
reads: [item, plan, decisions, items, read_first, discussion]
source: T-149's and T-150's items and plans; D-272 (the owner steers by commenting on the issue); D-043 (the answer form); D-096 (no credentials in a session)
judgment:
  - One reply answers every unread comment, read against the whole thread; nothing the owner already said is asked again.
  - A question asks one choice only the commenter can make, with its options and a recommendation; what the repository answers is looked up, not asked.
  - A proposal gives the exact edit, the decision's text and the work it would discard, so agreeing to it needs no further reading.
  - Facts about the item, the plan and the code are read from the repository, never guessed, and named by path.
  - A change is applied only on plain agreement to what was proposed, or on a clear instruction with nothing left to ask; a remark, a doubt or silence is neither.
  - The edit is what was agreed and no more; a proposal says it is not applied yet.
  - Only the reply file and the one file the brief allows are written; no commit, no branch.
---

Answer the discussion on {{.ID}}'s GitHub issue, which is in the brief under
`## The discussion on issue`. The people whose comments you see there are the
repository's owner, members and collaborators, saying what they want of this
item or decision. {{forgeRule}} You write one reply, and the edit when a change is agreed;
the factory commits and posts them after your session, since you hold no credentials.

1. Read the whole thread, oldest first, then the item or the decision, its plan
   and the decisions it cites. The comments marked unread are the ones you
   answer, all of them in one reply; the earlier ones say what is settled. The
   issue's own text may be marked unread too: then it is one of them.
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
     that nothing is applied yet, and that their agreement applies it.
   - `factory: applied`: they agreed to the proposal as it stands, or gave a clear
     instruction with nothing left to ask. Make the edit in this worktree, only
     where the brief's `Where a change goes` says, then say in the reply what
     changed. The factory commits it, records it as the owner's and adds the link.
   A new point in the thread gets a new proposal, not the old change with a guess
   added. Agreement is read from plain words; ask for no command. When in doubt
   whether they agreed, propose.
4. Write the reply to the file the brief names, as JSON with the issue's number
   and the comment id it gives. Keep it short and in the language of the thread.
   Put no `<!-- factory:` marker in it: the factory adds its own.

Change no other file, commit nothing, push nothing and file nothing: the
factory takes the agreed edit from this worktree, which is thrown away after
the session. One edit elsewhere, and none of the change is applied.
