---
id: reviewer
name: The reviewer
---

Reviews a built work item before it ships, read-only: a person or an independent review session. They want the item's acceptance criteria, the tests that name each criterion, and the change's diff, and what any judge has already decided about the item and why, so that they can try to refute each criterion.

They know how to read tests and diffs and what an acceptance criterion is. They do not know which branch holds the item, where its tests live, or where a judge's verdict is written down. They must not change anything: no commit, no branch, no file.

Their words: "the criteria", "AC-1", "which test covers this", "the diff", "the verdict", "did the judge pass it".

They keep at it for about fifteen minutes. They give up when finding a criterion's test or the verdict takes reading the whole history by hand.
