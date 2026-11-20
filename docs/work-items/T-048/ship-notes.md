## Not checked

- Pre-existing: `internal/runner/runner.go:289`: the runner builds the brief and drops `Brief.Notes`, so a `factory: verify:` (or review rules) note is seen only through `factory brief`, never in an automated `factory step` or `run`; T-045's notes had the same gap, and printing them from the runner is its own change.
- Nit: `factory brief --json`'s `notes` entries now carry their source label (`review rules: `, `verify: `); D-123 §3 records it, and no consumer in this repository reads the review notes' unlabelled text.
- Nit: `factory pr` reads only a bare `result: pass` or `result: fail` first line (case and spaces aside); `**result: pass**` reads as no result line and drafts. The build step says to write the line exactly; grading prose is what D-001 rules out.
