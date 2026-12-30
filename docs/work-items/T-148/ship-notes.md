# T-148 ship notes

`make bench B=replay` now scores a build by its item's criteria, one check each, where it ran the merge's own test files. The checks assert what a criterion says and no wording, and were each tried on two correct builds and on the base. `go run ./tools/replay … -try` runs that trial with no session. Of the ten cases' 36 criteria, 34 are checked and 2 dropped (D-273).

`Makefile` and `tools/process/replaycases_test.go` change (comments alone), and both are `checks:` paths, so the pull request is the owner's to merge (D-254). D-273 names them.

## What changed in tests that were there

T-128's and T-145's acceptance tests and `score_test.go` read `criteria` where they read `own`, and their fixtures gained a check file per case. T-148's acceptance tests are as their author wrote them.

## After the tests judge's first verdict (ad4b705)

- AC-5 lost its `[tried]` mark and has a test, over the real cases (D-274). `-try` now uses one checkout per case, not three, which saves about 35,000 files a run of that test.
- T-076's check of AC-5 looks for the options only in the brief's sections that speak of a stop; on the first parent it now fails for each option.
- T-048's check of AC-2 takes `verify` and `row` in either order, and T-097's of AC-4 no longer wants the word `record`; it reads what the entry says beyond the usage's placeholders.
- `/code-review` on `ad4b705..HEAD`: six findings. Five are fixed (a deadline a case, a limit on the nested `go test`'s width, and three layouts the two rewritten checks misread). The sixth, that `make test-fast` now takes about 90 s more, is recorded in D-274 and left below.

## After the tests judge's second verdict (831e6c3)

- The physical view's replay row says what `-try` leaves now: one checkout, `<ID>/score`, and a log per tree. `-try -case T-107` was run and its directory listed to check it.
- `acceptance.md` has a note that AC-5 has a test since D-274.
- The time `factory evidence` takes is under Not checked.

## Dropped criteria

| Criterion | Why |
|---|---|
| T-048 AC-5 | asks that the briefs print what they print at the base, so a check of it passes on the first parent |
| T-110 AC-2 | names nothing a user would see the parsed limit by; the first parent runs `timeout: 0` with no limit too |

Both were expected by the plan. T-112's AC-1, AC-2 and AC-4, which the plan doubted, are checked: the judge's brief names the answer's `.json` file on both builds.

## What was run

- `TestTryRealCases` (AC-5), which is `-try` over the ten cases in `make check`: 34 checked, 2 dropped, 0 faults, as the README states. With T-107's check made to pass on anything and the README's counts changed, it failed on both. It takes about 105 s alone here, and is a package of its own, `tools/replay/realcases`, since `tools/replay` with it took 359 s beside another suite.
- `-try` over the ten cases, by hand: `total: 34 checked, 2 dropped, 0 faults`, exit 0, in one command. Each `parent.log` was read: every check fails there for its criterion's reason.
- `-reference`, case by case: 34 of 34 criteria and 0 of 4 bug tests (BUG-029's one and BUG-023's three, all `fail`), with 4 bug tests left out. That is what the plan expected.
- `/code-review` on `origin/main...HEAD`: eight findings, all fixed. In the tool: a check that ends its process no longer costs the others their results (each is run again alone), `-try` notes a check with no result on the parent, and every case's report is built before any session starts. In the checks: T-044 AC-1, AC-2, AC-4 and AC-5, T-110 AC-1 and T-112 asked for a layout, a word order, a word list or a way to pass a file that their criteria leave free.

## At ship

The head read `verified` after `git merge origin/main`, which brought in only changes to other items' files. The tests judge's pass at b6603e3 holds, and the branch has no commit of its own outside `docs/work-items` since it, so neither `/code-review` nor the acceptance reviewer ran. The verdict has no findings and no `Pre-existing` line to file. The gate and the smoke are the runner's, after the session.

Gotchas: `factory evidence` and `factory pr` on this branch run longer than one session command may (600 s); see Not checked.

## Not checked

- Important: the ten other builds are written by hand, by the session that wrote the checks. They vary what a user sees and not the design, so a check can still ask too much of a build with another design; the review found six such places after `-try` was green. No independent build was at hand: `../software-factory-bench` is not on this machine. A build from the next real run can replace one (D-273).
- Important: no real replay ran, since it spends money and is the owner's. The new score has been seen on merges, on the other builds and on fixtures with a fake session only.
- Nit: T-107's check retitles the item, so the holder's branch has another name than the loser's. A build that names the holder only when both names are the same fails it.
- Nit: T-108's check makes the cleanup fail with a locked worktree. A build that removes a locked worktree by force has no failure to report there, and fails the check.
- Nit: T-112's check finds how `factory verdict` takes the answer by trying the ways its usage names. Where none works, all the criteria that need it fail together.
- Pre-existing: a bug's test still reads `build` when the build added a clashing helper to a test file its base had. AC-4 is about the held-out checks only.
- Nit: `TestTryRealCases` creates about 40,000 files under `TMPDIR` (one count, that test alone), so `make test-churn`, which no gate runs, is further above its bound of 140,000, which T-123's notes already found passed (143,068). The bound is left as it is: raising it is a decision with three full runs behind it (D-247), and 150,000 is its ceiling (D-274).
- Nit: `make test-fast` runs `TestTryRealCases` too, about 90 s more on each loop, though few changes can affect it. Leaving it out needs an exception in the `Makefile` (D-274).
- Nit: `factory evidence`, and `factory pr`, which runs it, take long on this branch. Each of up to ten mutants runs every criterion's tests again: about 109 s for `tools/replay/realcases` and 99 s for `tools/replay`, so about 35 minutes for ten, and some 10 more for the runs on the head, the base and the unchanged scratch tree. That is an estimate from the tests judge's times; the judge stopped a run after 20 minutes, and none has been seen to finish. It prints nothing meanwhile, so silence is not a hang, and a session's command limit of 600 s is too short for it. Left: `mutants_max` is the adapter's, for every item, and a narrower AC-5 test would not try the ten real cases.
- Nit: the tests judge's last round (b6603e3) ran no mutant: its results come from `factory evidence` without the mutants command, for the time it takes.
