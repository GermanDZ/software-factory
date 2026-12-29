---
judge: tests
verdict: pass
sha: bce826b17c775f62b37f543bcd0272db87d60a56
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line | On base | Mutants |
|----|------------------|-------------|---------|---------|
| AC-1 | `cmd/factory/statustest/audit_test.go:179` TestDecisionsAudit "T-118 AC-1: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 2.674s` | red (fails) | 6/7 |
| AC-2 | `cmd/factory/statustest/audit_test.go:214` TestDecisionsAudit "T-118 AC-2: …" | `ok …/cmd/factory/statustest 2.674s` | red (fails) | 6/7 |
| AC-3 | `cmd/factory/statustest/audit_test.go:258` TestDecisionsAudit "T-118 AC-3: …" | `ok …/cmd/factory/statustest 2.674s` | red (fails) | 6/7 |
| AC-4 | `cmd/factory/statustest/audit_test.go:363` TestDecisionsAuditRead "T-118 AC-4: …" | `ok …/cmd/factory/statustest 2.674s` | red (fails) | 6/7 |
| AC-5 | `cmd/factory/statustest/audit_test.go:385` TestDecisionsAuditRead "T-118 AC-5: …" | `ok …/cmd/factory/statustest 2.674s` | red (fails) | 6/7 |
| AC-6 | `cmd/factory/statustest/audit_test.go:318` TestDecisionsAudit "T-118 AC-6: …" | `ok …/cmd/factory/statustest 2.674s` | red (fails) | 6/7 |
| smoke | `make smoke` | `smoke: pass` | | |

Every criterion's test runs `cli.Run` in-process on a real fixture repository (`auditRepo`: a bare origin and a clone, decisions proposed then judged, D-1's Decision rewritten in the judge's commit, D-2's edited on the base later) and reads the command's stdout, stderr, exit code and the sheet back from disk. On the base each fails by its assertions (the base's `decisions` ignores the flags and prints its list), and the assertions check text the fixture's history holds only in the first version (`first-D-1`, never `EDITED-D-1` or `LATER-D-2`), so they would not pass with `AsProposed` reading the current file. The surviving mutant is not tied to one criterion (6/7 on every row); the tests kill `--audit 0` being accepted, the sampled line, the seed line and the sheet. `TestAuditSample` adds `testing/quick` properties for the sample (order-independence, prefix, no repeat), and `TestAsProposed` unit-tests the first-version read. A manual run on this repository (`bin/factory --offline decisions --audit 2 --seed 5`, then `--audit-read` on a labelled sheet) printed the seed, two decisions with Context and Decision and no status, the sheet path, and `agree 1/1 (100%)` / `skipped 0`.

Docs: the development view's `factory decisions` row, `internal/state`'s row and the read-only invariant name the audit (D-229), scenario T-118 names the tests, `CLAUDE.md`'s commands paragraph adds the flags, and `help.go` and the usage line say the new flags. D-228 and D-229 are new files, accepted by the owner judge with verdicts; no existing decision is edited. The item's `status` is `in-progress`, which says no more than the tests.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `audit_test.go` and `auditflags_test.go` sit in `statustest` (the `decisions` command's package, beside `decisions_test.go`), their helpers are prefixed `audit*`, and every top-level test and subtest calls `t.Parallel()` first; `cmd/factory/internal/cli/audit_test.go` is a unit test of the unexported `auditSample` and calls `t.Parallel()` |
| R-4 | held: `audit.go` prints only on `p.stdout`, resolves paths by `p.abs`, and reads no environment and starts no child; the seed comes from `math/rand/v2`, not the process's environment |

## Findings

- no findings
