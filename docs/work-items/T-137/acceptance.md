---
tests: [tools/process/viewsbudget_acceptance_test.go]
---

Both criteria are subtests of one test, `TestAcceptanceT137ViewsBudget`, which reads the real views and holds its own checker. The small synthetic views inside each subtest pass today: they show that the checker fails where the criterion says. What fails until the build is the real tree. To run one criterion: `go test -count=1 -run 'TestAcceptanceT137ViewsBudget/T-137_AC-2' ./tools/process`.

- AC-1: subtest "T-137 AC-1: …". Every `##` section of the development, logical and process views is at most 12,000 bytes, measured as `brief.Heading` cuts it (D-260). On the base seven sections fail, none in the process view. On synthetic views: 12,000 bytes passes and 12,001 fails, naming the file, the section and the size; bytes count, not characters; `###` parts count toward their `##`; a `## ` line inside a fence starts no section; a view with no `##` section, or with a fence never closed, fails.
- AC-2: subtest "T-137 AC-2: …". Every row of the development view's `## Package map` is at most 600 bytes without its newline. On the base 27 rows fail. On a synthetic map: 600 bytes passes and 601 fails, naming every package of the row and no other; the first and last rows are measured; a long row in another section is not reported; a missing map, or one with no rows, fails.
