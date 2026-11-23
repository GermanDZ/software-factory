---
judge: spec
verdict: fail
sha: c22ca2ac37ddbd1d9d965e7a3455378e7b99cda3
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3 |
| 2 one session's worth | yes | one step file, one command in `Runner.Retro`'s shape, one adapter line, two views |
| 3 scope in and out | yes | Scope |
| 4 no open call | no | AC-3, Notes (second run the same day) |
| 5 within the vision | yes | vision.md "In scope", D-140 §2, §5.2 |

## Findings

- 1 testable from outside, AC-3: "`factory journeys` read at that branch exits zero" names a command that cannot be run at a branch: `factory journeys` reads the base alone (`cmd/factory/internal/cli/journeys.go:21`, T-077 AC-5) and has no ref flag, and the Scope adds none, so a test cannot run it and the builder must guess whether to add a flag or to call `product.Load` at the branch. A persona that does not parse, or a journey naming a persona with no file, is also not covered by "a journey that does not parse". Smallest rewrite: "... and the product directory at that branch holds no fault `factory journeys` reports at the base (T-077 AC-3); a session that leaves no new or changed persona or journey, or leaves one with such a fault, is reported stuck naming the file and the fault, with one run-log line (`item -`, `step study-design`), as `factory retro` is."
- 4 no open call, AC-3: success is "holds a persona or a journey that the base does not hold, or holds differently", but the Notes say a second run the same day adds to the same `docs/study-design-<date>` branch; that branch already differs from the base after the first run, so a second session that writes nothing would read as success. `Runner.Retro` compares with what the dated branch held before the session (`internal/runner/retro.go:43-60`). Smallest rewrite: "holds a persona or a journey that neither the base nor that branch before the session held, or held differently", and add a sentence (to AC-3 or as a separate criterion) that a second run the same day succeeds only on its own change.
