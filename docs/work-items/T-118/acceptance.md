---
tests: [cmd/factory/statustest/audit_test.go]
---

All tests run `factory decisions` in-process on `auditRepo`, a fixture in the same file: D-1 accept (its judge edits status, adds Accepted by and rewrites the Decision in the verdict's commit), D-2 `Supersede` (its Decision edited on the base later), D-3 person (no Context), D-4 with no verdict.

- AC-1: `TestDecisionsAudit` "T-118 AC-1": `--audit 3 --seed 1` prints `seed 1` first, each judged decision once with its id and title, its Context and its whole first-version Decision. It never prints the judge's or the base's later edits, status, Accepted by, Origin, Consequences, Supersedes, a verdict word, the judgment's body, or D-4.
- AC-2: `TestDecisionsAudit` "T-118 AC-2": two runs with `--seed 7` (and two with `--audit 2 --seed 42`) print the same decisions in the same order. A run with no `--seed` prints `seed <k>`, and a rerun with that seed prints the same sample.
- AC-3: `TestDecisionsAudit` "T-118 AC-3": the sheet at `--out` holds exactly one `<id>\t` line per sampled decision, in the printed order, and the output names the path. With no `--out`, the same sheet is `audit-sheet.tsv` in the command's directory. An existing sheet is refused (exit non-zero, the path on stderr, bytes unchanged; plan D-B §1).
- AC-4: `TestDecisionsAuditRead` "T-118 AC-4": a mixed sheet prints `agree 2/3 (67%)`, with labels and verdicts compared case-insensitively. Other sheets print `agree 1/3 (33%)` and `agree 3/3 (100%)`.
- AC-5: `TestDecisionsAuditRead` "T-118 AC-5": the mixed sheet prints exactly one `differ D-2 owner=person judge=Supersede` (the verdict's case is not checked) and `skipped 4`, exit 0. A sheet with no labels prints `agree 0/0`, no differ line, `skipped 3`, exit 0. A missing sheet exits non-zero (plan D-B §4).
- AC-6: `TestDecisionsAudit` "T-118 AC-6": `--audit 5` over three judged decisions prints `sampled 3 of 5 asked` and samples all three. `--audit 3` prints no such line, and `--audit 0` is refused (plan D-B §5).
