---
judge: spec
verdict: fail
sha: 576b02a1b8b4590480865f49e52fc4b9d8a71cb0
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-5 |
| 2 one session's worth | yes | adapter field, a parsing package, one command with `--json`, docs; a plan can stage it |
| 3 scope in and out | yes | Scope: In and Out name T-078, T-079, T-080 and status rows |
| 4 no open call | no | Notes (unique `E-n`) against AC-3 |
| 5 within the vision | yes | vision.md In scope: studying a product (D-140) |

## Findings

- 1 testable from outside, AC-5: it holds three outcomes in one criterion (read from the base; no `product:` makes `journeys` say so and exit zero; `status` is unchanged), and "`factory status` prints what it prints at the base" names no output a test can compare against, since status always reads the base; split it into AC-5 "A journey edited only in the checkout, or only on a pushed branch, does not change what `factory journeys` prints; the base's copy is listed" and AC-6 "With no `product:` in the adapter, `factory journeys` prints that no product directory is declared and exits zero, and `factory status` prints the same rows as for the same repository before `product:` existed" (or name the exact comparison the test makes).
- 4 no open call, AC-3: the Notes draft that an expectation's id is unique in its journey (and that `E-1` never counts for `E-10`), but no criterion says what `factory journeys` does with a duplicate `E-n`, nor with a persona file whose frontmatter `id` is not its slug, so the build would decide; add "an expectation id repeated in its journey" and "a persona whose `id` is not its file name" to AC-3's list of faults, or write in the Notes that they are accepted.
