# T-023 ship notes

Summary: the gate passed at fcbf0aa (make check, smoke pass). The tests judge's verdict (pass, 2015380) holds for this head; the branch has no commits of its own outside `docs/work-items` since it, so `/code-review` was not run again (the build ran it before the judge) and the acceptance reviewer was not started.

Test plan: `factory gate T-023` (make check, make smoke); `factory state T-023` read `verified`; `factory evidence T-023`.

Gotchas: the review-thread query was never run against real GitHub (see below).

## Not checked

- A stage of several (a criterion no test names) with an open pull request is not checked for unpushed code: a review fix the build commits there, not pushed, can read `shipped`, next merge (code review, finding 1). Every item this repository ships today names all its criteria in one pull request; the fix needs a decision on what such an item reads (it is not `built`).
- A review fix that only touches `items_dir` (the item or the plan), with no tests judge, reads `shipped` while unpushed: the no-judge check compares only outside `items_dir`, because the ship's own records there are committed after `factory pr` (code review, finding 2, in part). With the tests judge running, the build deletes the verdict with such a fix, and the new verdict's sha is not the one the body names, so it reads `verified` and ship pushes.
- A local branch that diverged from its remote (a suggestion committed on GitHub while the build fixed another thread locally) is read from the remote, so the local fix is not seen (code review, finding 7). It is the same rule as every other claim (D-020); the build should fetch first.
- The engine reads the pull request's body, a text the owner can edit, to tell that `factory pr` updated it (code review, finding 12). A marker pr owns (the `factory/gate` status, or an HTML comment) would be sturdier; kept as the plan chose, with the phrase in one function both sides use.
- One more `gh api graphql` call per open pull request that would read `shipped`, on every engine read, tools included; the body is fetched for merged and closed pull requests too (code review, finding 13). Not cached: the engine stores nothing between reads.
- The capping of findings and threads, and the cut on a rune boundary, exist in two places (`findingNotes` and `reviewed`; `state.cut` and `tools.cutBytes`) (code review, findings 10 and 11): left as they are to keep this change's diff small.
- The real GitHub GraphQL answer was not fetched here: the query was written against GitHub's schema (`reviewThreads`, `authorAssociation`, `state`, `totalCount`, `pageInfo`) and tested with a fake `gh`.
