## Not checked

- The build's `/code-review` (medium) found that a fix the ship commits after its own review gets no `/code-review` later. A verified ship sees no commit since the new verdict's sha. Left: the tests judge sees that fix before the ship runs again, and the next items' run log will show whether it matters (D-039 §4).
- The build's `/code-review` found that a build run one named stage per session, or resumed at `building`, reviews the whole branch-vs-base diff each time, so earlier stages are reviewed again. Left: since BUG-010 one session builds every stage, so a named stage is the exception; reviewing since the last reviewed commit would need a record of it, which D-039 §2 declined.
- The build's `/code-review` found that a repository with no tests judge pays two full reviews per item: the build's and the ship's. Left: the plan chose this, and D-039's Consequences state it.
