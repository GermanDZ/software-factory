# T-091 ship notes

## Summary

The owner judge's person verdict now asks for `## Doing`, `## Options`, `## Recommendation` and `## Blocked`. The engine reads them onto the needs-person row (`pick:` and `blocks:` in `factory status`, all four in `--json` and the dashboard). A try record can close the same try of other done items through `also`. Ship: origin/main was already merged, and the tests judge's pass at e561a0f holds for this head. No commit outside `docs/work-items` has come since, so `/code-review` and the acceptance reviewer did not run. AC-5 is `[tried]` and ships open (D-085).

Test plan: `make check` green at this head (lint, every test, build).

Gotchas: a person verdict's `## Options` and `## Read` lines are also findings (see Not checked).

No pull request template in the repository.

## Owed checks

AC-5 `[tried]`: after the merge, run `factory status --all` and `factory dashboard` on the next needs-person row the owner judge writes.

## Not checked

- Important (answered by D-166's Consequences, not changed): a person verdict's `## Options` and `## Read` lines are also findings, so they appear among the needs-person row's notes after "its findings:". `Verdict.Findings` reads every `- ` line of the body; the plan chose to leave it (its `## For the build session`), and the gotcha says so. Narrowing `Findings` to `## Reasons` would change every judge's verdict reading, which is its own item.
- Nit: a note for an `also` entry that closes nothing sits on the record's item's `done` row, built in `Engine.All`, so it shows under `factory status --all` and its `--json`, which is what AC-4 asks, and not under `factory state <ID>` or plain `factory status`.
- Nit: `Verdict.Ask` reads a section only under a heading written exactly `## Doing`, `## Options`, `## Recommendation` or `## Blocked`; `## Recommendation:` or `## Doing (person only)` yields nothing, and a `# ` line inside a fence in a section ends it. The step's templates write the exact headings and the gotcha names the rule; the engine never requires the sections (D-001).
