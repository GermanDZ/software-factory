---
judge: spec
verdict: fail
sha: 40be61ae9506775304310fabadfc70b43ca97d26
step_hash: 39a04210de02
release: v0.1.1-0.20261120153134-278a5fbe7787
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3, AC-5, AC-6 |
| 2 one session's worth | yes | a plan can stage it: adapter field and matching (AC-1, AC-2, AC-4, AC-6), then step text (AC-3, AC-5) and this repository's `docs/review.md` |
| 3 scope in and out | yes | `## Scope` |
| 4 no open call | no | AC-1 |
| 5 within the vision | yes | matching is a tool (D-007); the engine grades nothing and routes on nothing (D-001) |

## Findings

- 1 testable from outside, AC-5: `factory brief --step retro` can't run. `factory brief` takes `<ID>` as a required argument (`cmd/factory/internal/cli/cli.go:404`, usage `factory brief <ID> [--step S]`), and the retrospective is a project step with no item, rendered by `brief.Project` inside `factory retro` (`internal/runner/retro.go:64`, D-050 §1), so no test can reach the criterion as written. Smallest rewrite: name an output that exists, e.g. "the prompt `factory retro` sends, and `skills/sf-retro/SKILL.md`, tell the session that …". Keep the rest of the sentence.
- 1 testable from outside, AC-3: three outcomes share one criterion: the build and ship briefs print the matched rules, both steps tell the session to give them to `/code-review`, and the tests judge step asks for one row per matched rule. One test can't tell which of them failed. Smallest rewrite: split it into AC-3 (the build and ship briefs on a branch touching `internal/state/state.go` print the same `## Review rules for this diff` section as AC-1, plus a line telling the session to give those rules to `/code-review`) and AC-7 (the `judge-tests` brief tells the judge to write one row per matched rule in its verdict, `R-n` and `held` or the finding). Also name which diff the ship matches against: the whole branch against the base, or only the commits since the tests verdict's sha (D-039 §2).
- 1 testable from outside, AC-6: "prints what it prints at the base" gives a test nothing to compare against, because a test runs one binary, not the base's. Smallest rewrite: "With no `review:` in the adapter, no brief prints a `## Review rules for this diff` section or a review-rules note, and the rest of each brief is unchanged."
- 4 no open call, AC-1: two calls the criterion depends on are left to the build, and a later session would reopen them. First, which glob syntax `paths:` takes: Go's `path.Match` has no `**`, and the only example, `internal/state/state.go`, doesn't settle it. Second, which paths count as changed: `<base>...HEAD` (the branch's own changes, as D-039 §1) or a two-dot diff. Smallest rewrite: add a Notes line, "Draft decision (agent's choice): `paths:` globs are matched with <named syntax, e.g. `**` for any depth> against the paths `git diff --name-only <base>...HEAD` lists", and keep AC-1 as it is.
- Why, second paragraph: it cites the "fourth landscape read, 2026-11-17", but the REVIEW.md source is the fifth read of 2026-11-17 (`docs/landscape.md:169`, row at :181), which Notes cite correctly. Smallest rewrite: change "fourth" to "fifth".
