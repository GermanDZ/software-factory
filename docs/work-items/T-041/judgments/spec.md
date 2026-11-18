---
judge: spec
verdict: fail
sha: 1785ee53b0168b66b81063666dff8fa5f4cde023
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-6 each reach a fake `claude`, a bare origin, a fake forge, the run log or `factory brief` |
| 2 one session's worth | yes | the Notes' split of ship (AC-5, ship's part of AC-6) lets a plan stage it |
| 3 scope in and out | yes | adopt is a named exception, inception an owner question with a recommendation, dashboard and read-only engine forge calls out |
| 4 no open call | no | AC-3 "a build"; the in-session `factory claim`; build's thread replies through `gh api graphql` |
| 5 within the vision | yes | |

## Findings

- 4 no open call, AC-3 ("a build") and Scope's second bullet ("for each step whose session leaves commits on a branch"): build and judge-tests are told not to push today, on purpose (`steps/build.md:55,85` "Don't push; the ship step pushes after the gate", `steps/judge-tests.md:142`). The engine reads a local branch ahead of its remote as moved on (`docs/design.md:71`), and D-024 §4 and D-042 §4 rely on a fix staying unpushed until the ship's gate. A runner push after every build would change when an open pull request gets new commits and what the item reads, and nothing records that call. The smallest rewrite: drop "a build" from AC-3 and say in Scope that the `push` after tool runs only after the steps whose body says push today (item, plan, revise-item, judge-spec, judge-questions, judge-owner, retro, and inception if the owner says yes), so build and judge-tests stay unpushed until ship. Or keep it and draft a decision in Notes that build pushes after its session, saying what that does to D-024 §4 and D-042 §4.
- 4 no open call, Scope and AC-4: `factory claim` pushes the claim branch, and build (`steps/build.md:23`), judge-spec (`steps/judge-spec.md:24`), revise-item (`steps/revise-item.md:23`) and judge-questions (`steps/judge-questions.md:26-28`) run it inside the session. Only plan lists `before: [claim]` (`steps/plan.md:10`). With the credentials removed and `remote.origin.pushurl` pointed at nothing, those in-session claims can't push, and AC-4 checks only for literal `git push` and `gh` lines, so a brief that still says `factory claim T-n` would pass it. The smallest rewrite: add a Scope line that these steps gain `before: [claim]`, as D-047 §6 did for plan, and extend AC-4 to "prints no `git push`, `gh …`, `factory claim`, `factory gate` or `factory pr` line that the session must run".
- 4 no open call, Scope and AC-1: the build step replies to review threads through `gh api graphql` with `addPullRequestReviewThreadReply` (`steps/build.md:50-51`, T-040's `commented` path). AC-1 denies every `gh` call, and nothing in the item says who posts those replies afterwards, so a `commented` item could never get its threads answered. The smallest rewrite: add a Scope line and a criterion, for example "AC-7 a build session on a `commented` item writes its thread replies to a file in its worktree; a runner after tool posts them on the fake forge, and the run log lists it as a tool run". Or record in Notes, as a draft decision, that thread replies are left out and how a `commented` item moves on without them.
