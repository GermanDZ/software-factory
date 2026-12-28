---
step: judge-tests
replace: "For each AC-n of the item not marked `[tried]`, try to refute it:"
---

Before you try to refute any criterion, do these three things, in this order:

1. Write down the change's intent, in two or three sentences, from the item
   and, where there is one, its plan: what is wrong or missing today, and what
   someone using the system should see once the change is in. Take it from
   them, not from the diff, which shows only what was built.
2. Read the files around the diff, not only its hunks: each changed file
   whole, the callers of what changed, the code it calls, and the tests beside
   it. Look for what the change should have touched and did not, and for what
   relied on the old behaviour.
3. Restate each criterion in your own words: the input or state it starts
   from, what must be seen from outside, and a case near it that would break
   it. Where your restatement and the test check different things, refute the
   criterion there first.

Put the intent and the restatements in the answer's `body`, under
`## Intent`, ahead of `## Criteria`: the intent as prose, the restatements as
a table, `| AC | In my words |`, never as `- ` lines.

For each AC-n of the item not marked `[tried]`, try to refute it:
