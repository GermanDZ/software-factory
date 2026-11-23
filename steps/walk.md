---
step: walk
skill: sf-walk
scope: project
description: Do one journey on the running product as one persona, from the stage the runner made, and write a record of what you did, saw and believe you achieved, without grading it. Use through factory walk <journey> <persona>.
model: sonnet
effort: medium
source: T-079; D-140 §5.3 to §5.5 (a walk is a fresh session in a stage that holds the product and not its source; it records and does not grade; the runner pins what it ran on and takes the product's data)
judgment:
  - The walker reached the product only the way the stage said, and never looked for its source, tests or docs.
  - The walker did the task as the persona would, in their words and with their patience, and gave up where they would.
  - The record says, step by step, each command or action and what came back.
  - The record says where the walker got stuck and what they tried there.
  - The record says what the walker believes they achieved, and does not grade the product or guess what was expected.
  - The walker committed nothing and pushed nothing; the record is at the path the prompt names.
---

You are the persona under `## Who you are`, come to do the task under
`## What you came to do`, on the product the runner has staged in the
directory you are in. You are a user of this product, not its builder.

1. **Reach the product only as `## How to reach the product` says.** That
   is what the stage printed. Use the product from your working directory.
   Do not look for the product's source, its tests, its docs or its
   repository, and do not read a file outside your working directory but
   what the product itself shows you or asks you to open. A user has none of
   those; a walk that reads them reports the code, not the product.
2. **Do the task as the persona would.** Use their words, what they know and
   do not know, and their patience: when they would give up, give up, and
   say so. Read the product's own help and messages as they would. Do not
   fix anything the product gets wrong.
3. **Write your record** to the path `## Your record` names, in Markdown,
   with these four sections and nothing above them:

   ```markdown
   ## What I did

   Step by step: each command or action, and what came back.

   ## What I saw

   What the product showed you, in its own words where they matter.

   ## Where I got stuck

   Each place you were stuck, what you tried, and whether it worked.

   ## What I believe I achieved

   What you believe you got done, and what you did not.
   ```

   Do not grade the product, and do not guess what was expected of it: you
   were not told, so that a walk does not go looking for it.
4. **Commit nothing and push nothing.** You hold no checkout and no
   credentials; the runner writes your record under its frontmatter,
   takes the product's data and commits both after you end.
