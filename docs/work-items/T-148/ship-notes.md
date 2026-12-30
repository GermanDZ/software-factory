# T-148 ship notes

`make bench B=replay` now scores a build by its item's criteria, one check each, where it ran the merge's own test files. The checks assert what a criterion says and no wording, and were each tried on two correct builds and on the base. `go run ./tools/replay … -try` runs that trial with no session. Of the ten cases' 36 criteria, 34 are checked and 2 dropped (D-273).

`Makefile` and `tools/process/replaycases_test.go` change (comments alone), and both are `checks:` paths, so the pull request is the owner's to merge (D-254). D-273 names them.

## What changed in tests that were there

T-128's and T-145's acceptance tests and `score_test.go` read `criteria` where they read `own`, and their fixtures gained a check file per case. T-148's acceptance tests are as their author wrote them.

## Dropped criteria

| Criterion | Why |
|---|---|
| T-048 AC-5 | asks that the briefs print what they print at the base, so a check of it passes on the first parent |
| T-110 AC-2 | names nothing a user would see the parsed limit by; the first parent runs `timeout: 0` with no limit too |

Both were expected by the plan. T-112's AC-1, AC-2 and AC-4, which the plan doubted, are checked: the judge's brief names the answer's `.json` file on both builds.

## Owed checks

- AC-5 [tried]: after the merge, run `go run ./tools/replay -cases benchmarks/replay/cases.yml -out <empty dir outside the checkout> -try`. It starts no session and spends nothing. It should end `total: 34 checked, 2 dropped, 0 faults` and exit 0, as `benchmarks/README.md` says.
