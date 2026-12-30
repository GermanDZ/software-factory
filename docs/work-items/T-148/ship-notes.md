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

## What was run

- `-try` over the ten cases: `total: 34 checked, 2 dropped, 0 faults`, exit 0, in one command. Each `parent.log` was read: every check fails there for its criterion's reason.
- `-reference`, case by case: 34 of 34 criteria and 0 of 4 bug tests (BUG-029's one and BUG-023's three, all `fail`), with 4 bug tests left out. That is what the plan expected.
- `/code-review` on `origin/main...HEAD`: eight findings, all fixed. In the tool: a check that ends its process no longer costs the others their results (each is run again alone), `-try` notes a check with no result on the parent, and every case's report is built before any session starts. In the checks: T-044 AC-1, AC-2, AC-4 and AC-5, T-110 AC-1 and T-112 asked for a layout, a word order, a word list or a way to pass a file that their criteria leave free.

## Not checked

- Important: the ten other builds are written by hand, by the session that wrote the checks. They vary what a user sees and not the design, so a check can still ask too much of a build with another design; the review found six such places after `-try` was green. No independent build was at hand: `../software-factory-bench` is not on this machine. A build from the next real run can replace one (D-273).
- Important: no real replay ran, since it spends money and is the owner's. The new score has been seen on merges, on the other builds and on fixtures with a fake session only.
- Nit: T-107's check retitles the item, so the holder's branch has another name than the loser's. A build that names the holder only when both names are the same fails it.
- Nit: T-108's check makes the cleanup fail with a locked worktree. A build that removes a locked worktree by force has no failure to report there, and fails the check.
- Nit: T-112's check finds how `factory verdict` takes the answer by trying the ways its usage names. Where none works, all the criteria that need it fail together.
- Pre-existing: a bug's test still reads `build` when the build added a clashing helper to a test file its base had. AC-4 is about the held-out checks only.
