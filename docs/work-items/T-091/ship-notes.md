# T-091 ship notes

## Not checked

- Important (answered by D-166's Consequences, not changed): a person verdict's `## Options` and `## Read` lines are also findings, so they appear among the needs-person row's notes after "its findings:". `Verdict.Findings` reads every `- ` line of the body; the plan chose to leave it (its `## For the build session`), and the gotcha says so. Narrowing `Findings` to `## Reasons` would change every judge's verdict reading, which is its own item.
- Nit: a note for an `also` entry that closes nothing sits on the record's item's `done` row, built in `Engine.All`, so it shows under `factory status --all` and its `--json`, which is what AC-4 asks, and not under `factory state <ID>` or plain `factory status`.
- Nit: `Verdict.Ask` reads a section only under a heading written exactly `## Doing`, `## Options`, `## Recommendation` or `## Blocked`; `## Recommendation:` or `## Doing (person only)` yields nothing, and a `# ` line inside a fence in a section ends it. The step's templates write the exact headings and the gotcha names the rule; the engine never requires the sections (D-001).
